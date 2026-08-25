package worker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"file_sharing_platform/internal/models"
	"file_sharing_platform/internal/repository"
)

type Worker struct {
	jobRepo  repository.JobRepository
	fileRepo repository.FileRepository
	logger   *slog.Logger
	dataDir  string
}

func NewWorker(jobRepo repository.JobRepository, fileRepo repository.FileRepository, logger *slog.Logger) *Worker {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	return &Worker{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
		logger:   logger,
		dataDir:  dataDir,
	}
}

func (w *Worker) Start(ctx context.Context) {
	w.logger.Info("Starting background worker")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Stopping background worker")
			return
		case <-ticker.C:
			w.processNextJob(ctx)
		}
	}
}

func (w *Worker) processNextJob(ctx context.Context) {
	job, err := w.jobRepo.DequeueJob(ctx, "FILE_ASSEMBLY")
	if err != nil {
		if err.Error() != "no rows in result set" {
			// Not a pgx.ErrNoRows type check for brevity, assuming standard no rows behavior
			w.logger.Debug("failed to dequeue job", "error", err)
		}
		return
	}

	w.logger.Info("Processing job", "id", job.ID, "type", job.Type)

	err = w.assembleFile(ctx, job.Payload)
	if err != nil {
		w.logger.Error("Job failed", "id", job.ID, "error", err)
	} else {
		w.logger.Info("Job completed successfully", "id", job.ID)
	}

	if markErr := w.jobRepo.CompleteJob(ctx, job.ID, err); markErr != nil {
		w.logger.Error("Failed to mark job complete", "id", job.ID, "error", markErr)
	}
}

type AssemblyPayload struct {
	FileID      string `json:"file_id"`
	TotalChunks int    `json:"total_chunks"`
}

func (w *Worker) assembleFile(ctx context.Context, payloadStr string) error {
	var payload AssemblyPayload
	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return err
	}

	fileID := payload.FileID
	totalChunks := payload.TotalChunks

	chunkDir := filepath.Join(w.dataDir, "chunks", fileID)
	targetDir := filepath.Join(w.dataDir, fileID)
	
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	targetPath := filepath.Join(targetDir, "file")
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer targetFile.Close()

	hasher := sha256.New()
	writer := io.MultiWriter(targetFile, hasher)

	for i := 0; i < totalChunks; i++ {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", i))
		chunkFile, err := os.Open(chunkPath)
		if err != nil {
			return fmt.Errorf("missing chunk %d: %v", i, err)
		}

		if _, err := io.Copy(writer, chunkFile); err != nil {
			chunkFile.Close()
			return fmt.Errorf("failed to write chunk %d: %v", i, err)
		}
		chunkFile.Close()
	}

	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Update file status and checksum in DB
	err = w.fileRepo.UpdateFileStatus(ctx, fileID, models.FileStatusAvailable)
	if err != nil {
		return err
	}

	err = w.fileRepo.UpdateChecksum(ctx, fileID, checksum)
	if err != nil {
		w.logger.Error("Failed to update checksum", "error", err)
	}

	// Cleanup chunks
	os.RemoveAll(chunkDir)

	return nil
}
