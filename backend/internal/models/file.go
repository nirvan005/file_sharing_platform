package models

import (
	"time"
)

type FileStatus string

const (
	FileStatusUploading  FileStatus = "UPLOADING"
	FileStatusPending    FileStatus = "PENDING"
	FileStatusProcessing FileStatus = "PROCESSING"
	FileStatusAvailable  FileStatus = "AVAILABLE"
)

type File struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Size       int64      `json:"size"`
	MimeType   string     `json:"mime_type"`
	Status     FileStatus `json:"status"`
	OwnerID    string     `json:"owner_id"`
	OwnerEmail string     `json:"owner_email,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type SharePermission string

const (
	SharePermissionRead  SharePermission = "READ"
	SharePermissionWrite SharePermission = "WRITE"
)

type Share struct {
	ID         string          `json:"id"`
	FileID     string          `json:"file_id"`
	UserID     string          `json:"user_id"`
	Permission SharePermission `json:"permission"`
	CreatedAt  time.Time       `json:"created_at"`
}

type FileWithShare struct {
	File
	Permission SharePermission `json:"permission,omitempty"`
	OwnerEmail string          `json:"owner_email,omitempty"`
}
