package repository

import (
	"context"
	"encoding/json"
	
	"file_sharing_platform/internal/database"
	"file_sharing_platform/internal/models"
)

type JobRepository interface {
	EnqueueJob(ctx context.Context, jobType string, payload interface{}) error
	DequeueJob(ctx context.Context, jobType string) (*models.Job, error)
	CompleteJob(ctx context.Context, id string, err error) error
}

type jobRepository struct {
	db *database.Database
}

func NewJobRepository(db *database.Database) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) EnqueueJob(ctx context.Context, jobType string, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO jobs (type, payload, status)
		VALUES ($1, $2, 'PENDING')
	`
	_, err = r.db.Pool.Exec(ctx, query, jobType, string(payloadBytes))
	return err
}

func (r *jobRepository) DequeueJob(ctx context.Context, jobType string) (*models.Job, error) {
	query := `
		UPDATE jobs
		SET status = 'PROCESSING', locked_until = NOW() + INTERVAL '5 minutes'
		WHERE id = (
			SELECT id
			FROM jobs
			WHERE type = $1 AND status = 'PENDING' AND (locked_until IS NULL OR locked_until < NOW())
			ORDER BY created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, type, payload, status, locked_until, retry_count, created_at
	`
	
	row := r.db.Pool.QueryRow(ctx, query, jobType)
	var job models.Job
	err := row.Scan(&job.ID, &job.Type, &job.Payload, &job.Status, &job.LockedUntil, &job.RetryCount, &job.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) CompleteJob(ctx context.Context, id string, jobErr error) error {
	status := "COMPLETED"
	if jobErr != nil {
		status = "FAILED"
	}
	query := `UPDATE jobs SET status = $1 WHERE id = $2`
	_, err := r.db.Pool.Exec(ctx, query, status, id)
	return err
}
