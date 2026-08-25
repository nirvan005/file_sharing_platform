package repository

import (
	"context"
	"errors"

	"file_sharing_platform/internal/database"
	"file_sharing_platform/internal/models"

	"github.com/jackc/pgx/v5"
)

type FileRepository interface {
	CreateFile(ctx context.Context, file *models.File) error
	GetFileByID(ctx context.Context, id string) (*models.File, error)
	GetFilesByOwner(ctx context.Context, ownerID string) ([]*models.File, error)
	GetSharedFiles(ctx context.Context, userID string) ([]*models.FileWithShare, error)
	DeleteFile(ctx context.Context, id string, ownerID string) error
	ShareFile(ctx context.Context, share *models.Share) error
	GetShare(ctx context.Context, fileID string, userID string) (*models.Share, error)
	UpdateFileStatus(ctx context.Context, id string, status models.FileStatus) error
	UpdateChecksum(ctx context.Context, id string, checksum string) error
	RenameFile(ctx context.Context, id string, ownerID string, newName string) error
	GetSystemMetrics(ctx context.Context) (int, int, int64, error)
}

type fileRepository struct {
	db *database.Database
}

func NewFileRepository(db *database.Database) FileRepository {
	return &fileRepository{db: db}
}

func (r *fileRepository) CreateFile(ctx context.Context, f *models.File) error {
	query := `
		INSERT INTO files (name, size, mime_type, status, owner_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.db.Pool.QueryRow(ctx, query, f.Name, f.Size, f.MimeType, f.Status, f.OwnerID).
		Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	return err
}

func (r *fileRepository) GetFileByID(ctx context.Context, id string) (*models.File, error) {
	query := `
		SELECT id, name, size, mime_type, status, owner_id, created_at, updated_at
		FROM files
		WHERE id = $1 AND deleted_at IS NULL
	`
	f := &models.File{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&f.ID, &f.Name, &f.Size, &f.MimeType, &f.Status, &f.OwnerID, &f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("file not found")
	}
	return f, err
}

func (r *fileRepository) GetFilesByOwner(ctx context.Context, ownerID string) ([]*models.File, error) {
	query := `
		SELECT f.id, f.name, f.size, f.mime_type, f.status, f.owner_id, u.email, f.created_at, f.updated_at
		FROM files f
		JOIN users u ON u.id = f.owner_id
		WHERE f.owner_id = $1 AND f.deleted_at IS NULL
		ORDER BY f.created_at DESC
	`
	rows, err := r.db.Pool.Query(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		f := &models.File{}
		if err := rows.Scan(&f.ID, &f.Name, &f.Size, &f.MimeType, &f.Status, &f.OwnerID, &f.OwnerEmail, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func (r *fileRepository) GetSharedFiles(ctx context.Context, userID string) ([]*models.FileWithShare, error) {
	query := `
		SELECT f.id, f.name, f.size, f.mime_type, f.status, f.owner_id, f.created_at, f.updated_at, s.permission, u.email as owner_email
		FROM files f
		JOIN shares s ON f.id = s.file_id
		JOIN users u ON f.owner_id = u.id
		WHERE s.user_id = $1 AND f.deleted_at IS NULL
		ORDER BY s.created_at DESC
	`
	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.FileWithShare
	for rows.Next() {
		f := &models.FileWithShare{}
		if err := rows.Scan(
			&f.ID, &f.Name, &f.Size, &f.MimeType, &f.Status, &f.OwnerID, &f.CreatedAt, &f.UpdatedAt,
			&f.Permission, &f.OwnerEmail,
		); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func (r *fileRepository) DeleteFile(ctx context.Context, id string, ownerID string) error {
	query := `
		UPDATE files
		SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
	`
	tag, err := r.db.Pool.Exec(ctx, query, id, ownerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("file not found or not authorized")
	}
	return nil
}

func (r *fileRepository) ShareFile(ctx context.Context, share *models.Share) error {
	query := `
		INSERT INTO shares (file_id, user_id, permission)
		VALUES ($1, $2, $3)
		ON CONFLICT ON CONSTRAINT shares_file_id_user_id_key 
		DO UPDATE SET permission = EXCLUDED.permission
		RETURNING id, created_at
	`
	err := r.db.Pool.QueryRow(ctx, query, share.FileID, share.UserID, share.Permission).
		Scan(&share.ID, &share.CreatedAt)
	return err
}

func (r *fileRepository) GetShare(ctx context.Context, fileID string, userID string) (*models.Share, error) {
	query := `
		SELECT id, file_id, user_id, permission, created_at
		FROM shares
		WHERE file_id = $1 AND user_id = $2
	`
	s := &models.Share{}
	err := r.db.Pool.QueryRow(ctx, query, fileID, userID).Scan(
		&s.ID, &s.FileID, &s.UserID, &s.Permission, &s.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("share not found")
	}
	return s, err
}

func (r *fileRepository) UpdateFileStatus(ctx context.Context, id string, status models.FileStatus) error {
	query := `
		UPDATE files
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	_, err := r.db.Pool.Exec(ctx, query, status, id)
	return err
}

func (r *fileRepository) UpdateChecksum(ctx context.Context, id string, checksum string) error {
	query := `UPDATE files SET checksum = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := r.db.Pool.Exec(ctx, query, checksum, id)
	return err
}

func (r *fileRepository) GetSystemMetrics(ctx context.Context) (int, int, int64, error) {
	query := `
		SELECT 
			COUNT(CASE WHEN status = 'UPLOADING' THEN 1 END) as active_transfers,
			COUNT(CASE WHEN status = 'AVAILABLE' THEN 1 END) as completed_transfers,
			COALESCE(SUM(CASE WHEN status = 'AVAILABLE' THEN size ELSE 0 END), 0) as total_bytes
		FROM files
		WHERE deleted_at IS NULL
	`
	var active, completed int
	var totalBytes int64
	err := r.db.Pool.QueryRow(ctx, query).Scan(&active, &completed, &totalBytes)
	return active, completed, totalBytes, err
}

func (r *fileRepository) RenameFile(ctx context.Context, id string, ownerID string, newName string) error {
	query := `
		UPDATE files
		SET name = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND owner_id = $3 AND deleted_at IS NULL
	`
	tag, err := r.db.Pool.Exec(ctx, query, newName, id, ownerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("file not found or unauthorized")
	}
	return nil
}
