package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"file_sharing_platform/internal/models"
	"file_sharing_platform/internal/repository"
)

type FileService interface {
	ListUserFiles(ctx context.Context, userID string) ([]*models.File, error)
	ListSharedWithMe(ctx context.Context, userID string) ([]*models.FileWithShare, error)
	DeleteFile(ctx context.Context, fileID string, userID string) error
	ShareFile(ctx context.Context, ownerID string, fileID string, targetEmail string, permission string) error
	RenameFile(ctx context.Context, fileID string, ownerID string, newName string) error
	InitUpload(ctx context.Context, ownerID string, name string, size int64, mimeType string) (*models.File, error)
	UploadChunk(ctx context.Context, ownerID string, fileID string, chunkIndex int, chunkData []byte) error
	CompleteUpload(ctx context.Context, ownerID string, fileID string, totalChunks int) error
}

type fileService struct {
	fileRepo repository.FileRepository
	userRepo *repository.UserRepository
	jobRepo  repository.JobRepository
}

func NewFileService(fileRepo repository.FileRepository, userRepo *repository.UserRepository, jobRepo repository.JobRepository) FileService {
	return &fileService{
		fileRepo: fileRepo,
		userRepo: userRepo,
		jobRepo:  jobRepo,
	}
}

func (s *fileService) ListUserFiles(ctx context.Context, userID string) ([]*models.File, error) {
	return s.fileRepo.GetFilesByOwner(ctx, userID)
}

func (s *fileService) ListSharedWithMe(ctx context.Context, userID string) ([]*models.FileWithShare, error) {
	return s.fileRepo.GetSharedFiles(ctx, userID)
}

func (s *fileService) DeleteFile(ctx context.Context, fileID string, userID string) error {
	// First check if file exists and who owns it
	file, err := s.fileRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}

	if file.OwnerID != userID {
		// check if user has WRITE permission
		share, err := s.fileRepo.GetShare(ctx, fileID, userID)
		if err != nil || share.Permission != models.SharePermissionWrite {
			return errors.New("unauthorized to delete this file")
		}
	}

	// Delete from DB. Note: delete only actually marks deleted_at if owner.
	// If shared user deletes, maybe they just remove the share? 
	// For simplicity, if they have WRITE, we let them soft delete the file for everyone.
	// Wait, the repository requires ownerID. Let's just pass file.OwnerID so it works, 
	// since we already authorized it above.
	return s.fileRepo.DeleteFile(ctx, fileID, file.OwnerID)
}

func (s *fileService) ShareFile(ctx context.Context, ownerID string, fileID string, targetEmail string, permission string) error {
	// 1. Verify file owner
	file, err := s.fileRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.OwnerID != ownerID {
		return errors.New("unauthorized: only owner can share file")
	}

	// 2. Find target user
	targetUser, err := s.userRepo.GetUserByEmail(ctx, targetEmail)
	if err != nil {
		return errors.New("target user not found")
	}

	if targetUser.ID == ownerID {
		return errors.New("cannot share file with yourself")
	}

	perm := models.SharePermissionRead
	if permission == string(models.SharePermissionWrite) {
		perm = models.SharePermissionWrite
	}

	// 3. Create share
	share := &models.Share{
		FileID:     fileID,
		UserID:     targetUser.ID,
		Permission: perm,
	}

	return s.fileRepo.ShareFile(ctx, share)
}

func (s *fileService) RenameFile(ctx context.Context, fileID string, ownerID string, newName string) error {
	return s.fileRepo.RenameFile(ctx, fileID, ownerID, newName)
}


func (s *fileService) getStorageDir() string {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "./data"
	}
	return dir
}

func (s *fileService) InitUpload(ctx context.Context, ownerID string, name string, size int64, mimeType string) (*models.File, error) {
	file := &models.File{
		Name:     name,
		Size:     size,
		MimeType: mimeType,
		Status:   models.FileStatusUploading,
		OwnerID:  ownerID,
	}

	if err := s.fileRepo.CreateFile(ctx, file); err != nil {
		return nil, err
	}

	// Create temp directory for chunks
	chunkDir := filepath.Join(s.getStorageDir(), "chunks", file.ID)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		// Log error in real app, but proceed since we can retry on chunk upload
	}

	return file, nil
}

func (s *fileService) UploadChunk(ctx context.Context, ownerID string, fileID string, chunkIndex int, chunkData []byte) error {
	// 1. Verify owner and file status
	file, err := s.fileRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.OwnerID != ownerID {
		return errors.New("unauthorized")
	}
	if file.Status != models.FileStatusUploading && file.Status != models.FileStatusPending {
		return errors.New("file is not in uploading state")
	}

	// 2. Save chunk
	chunkDir := filepath.Join(s.getStorageDir(), "chunks", fileID)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		return err
	}
	chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", chunkIndex))
	return os.WriteFile(chunkPath, chunkData, 0644)
}

func (s *fileService) CompleteUpload(ctx context.Context, ownerID string, fileID string, totalChunks int) error {
	// 1. Verify owner
	file, err := s.fileRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.OwnerID != ownerID {
		return errors.New("unauthorized")
	}

	// In a complete implementation, we'd verify all chunks exist here, 
	// but we'll let the worker handle assembly and error if missing.

	// 2. Update status to PENDING/PROCESSING so the worker can pick it up
	if err := s.fileRepo.UpdateFileStatus(ctx, fileID, models.FileStatusPending); err != nil {
		return err
	}

	// 3. We'll enqueue the job directly using the database pool from a jobRepo.
	payload := map[string]interface{}{
		"file_id":      fileID,
		"total_chunks": totalChunks,
	}
	return s.jobRepo.EnqueueJob(ctx, "FILE_ASSEMBLY", payload)
}
