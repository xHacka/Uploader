package models

import "time"

// Upload represents a file or text upload
type Upload struct {
	ID              int       `json:"id"`
	Filename        string    `json:"filename"`
	StoredFilename  string    `json:"stored_filename"`
	ContentType     string    `json:"content_type"` // "text" or "file"
	FileExtension   string    `json:"file_extension"`
	Size            int64     `json:"size"`
	SessionID       string    `json:"session_id"`
	CreatedAt       time.Time `json:"created_at"`
	Views           int       `json:"views"`
}

// Stats represents admin dashboard statistics
type Stats struct {
	TotalUploads   int   `json:"total_uploads"`
	TotalSize      int64 `json:"total_size"`
	UploadsToday   int   `json:"uploads_today"`
	TotalViews     int   `json:"total_views"`
}

