package models

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// InitDB initializes the SQLite database
func InitDB(filepath string) error {
	var err error
	DB, err = sql.Open("sqlite", filepath)
	if err != nil {
		return err
	}

	// Create config table for settings
	createConfigSQL := `CREATE TABLE IF NOT EXISTS config (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME NOT NULL
	);`
	_, err = DB.Exec(createConfigSQL)
	if err != nil {
		return err
	}

	// Initialize default upload token if not exists
	DB.Exec(`INSERT OR IGNORE INTO config (key, value, updated_at) VALUES ('upload_token', '', datetime('now'))`)

	// Create uploads table
	createTableSQL := `CREATE TABLE IF NOT EXISTS uploads (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filename TEXT NOT NULL,
		stored_filename TEXT NOT NULL UNIQUE,
		content_type TEXT NOT NULL,
		file_extension TEXT,
		size INTEGER NOT NULL,
		session_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		views INTEGER DEFAULT 0
	);`

	_, err = DB.Exec(createTableSQL)
	if err != nil {
		return err
	}

	// Create indexes for better performance
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_session_id ON uploads(session_id);")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_created_at ON uploads(created_at);")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_stored_filename ON uploads(stored_filename);")

	return nil
}

// CreateUpload inserts a new upload into the database
func CreateUpload(upload *Upload) error {
	query := `INSERT INTO uploads (filename, stored_filename, content_type, file_extension, size, session_id, created_at, views)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := DB.Exec(query, upload.Filename, upload.StoredFilename, upload.ContentType,
		upload.FileExtension, upload.Size, upload.SessionID, upload.CreatedAt, upload.Views)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	upload.ID = int(id)
	return nil
}

// GetUploadByStoredFilename retrieves an upload by its stored filename
func GetUploadByStoredFilename(storedFilename string) (*Upload, error) {
	upload := &Upload{}
	query := `SELECT id, filename, stored_filename, content_type, file_extension, size, session_id, created_at, views
		FROM uploads WHERE stored_filename = ?`

	err := DB.QueryRow(query, storedFilename).Scan(
		&upload.ID, &upload.Filename, &upload.StoredFilename, &upload.ContentType,
		&upload.FileExtension, &upload.Size, &upload.SessionID, &upload.CreatedAt, &upload.Views,
	)
	if err != nil {
		return nil, err
	}
	return upload, nil
}

// GetUploadByID retrieves an upload by its ID
func GetUploadByID(id int) (*Upload, error) {
	upload := &Upload{}
	query := `SELECT id, filename, stored_filename, content_type, file_extension, size, session_id, created_at, views
		FROM uploads WHERE id = ?`

	err := DB.QueryRow(query, id).Scan(
		&upload.ID, &upload.Filename, &upload.StoredFilename, &upload.ContentType,
		&upload.FileExtension, &upload.Size, &upload.SessionID, &upload.CreatedAt, &upload.Views,
	)
	if err != nil {
		return nil, err
	}
	return upload, nil
}

// GetUploadsBySession retrieves all uploads for a given session
func GetUploadsBySession(sessionID string) ([]*Upload, error) {
	query := `SELECT id, filename, stored_filename, content_type, file_extension, size, session_id, created_at, views
		FROM uploads WHERE session_id = ? ORDER BY created_at DESC`

	rows, err := DB.Query(query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var uploads []*Upload
	for rows.Next() {
		upload := &Upload{}
		err := rows.Scan(
			&upload.ID, &upload.Filename, &upload.StoredFilename, &upload.ContentType,
			&upload.FileExtension, &upload.Size, &upload.SessionID, &upload.CreatedAt, &upload.Views,
		)
		if err != nil {
			return nil, err
		}
		uploads = append(uploads, upload)
	}
	return uploads, nil
}

// GetAllUploads retrieves all uploads (for admin)
func GetAllUploads() ([]*Upload, error) {
	query := `SELECT id, filename, stored_filename, content_type, file_extension, size, session_id, created_at, views
		FROM uploads ORDER BY created_at DESC`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var uploads []*Upload
	for rows.Next() {
		upload := &Upload{}
		err := rows.Scan(
			&upload.ID, &upload.Filename, &upload.StoredFilename, &upload.ContentType,
			&upload.FileExtension, &upload.Size, &upload.SessionID, &upload.CreatedAt, &upload.Views,
		)
		if err != nil {
			return nil, err
		}
		uploads = append(uploads, upload)
	}
	return uploads, nil
}

// IncrementViews increments the view count for an upload
func IncrementViews(storedFilename string) error {
	query := `UPDATE uploads SET views = views + 1 WHERE stored_filename = ?`
	_, err := DB.Exec(query, storedFilename)
	return err
}

// DeleteUpload deletes an upload by ID
func DeleteUpload(id int) error {
	query := `DELETE FROM uploads WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// GetStats retrieves statistics for the admin dashboard
func GetStats() (*Stats, error) {
	stats := &Stats{}

	// Total uploads and size
	err := DB.QueryRow("SELECT COUNT(*), COALESCE(SUM(size), 0), COALESCE(SUM(views), 0) FROM uploads").
		Scan(&stats.TotalUploads, &stats.TotalSize, &stats.TotalViews)
	if err != nil {
		return nil, err
	}

	// Uploads today
	today := time.Now().Format("2006-01-02")
	err = DB.QueryRow("SELECT COUNT(*) FROM uploads WHERE DATE(created_at) = ?", today).
		Scan(&stats.UploadsToday)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
