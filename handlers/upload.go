package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"uploader/logger"
	"uploader/middleware"
	"uploader/models"
)

// TextUploadRequest represents a text upload request
type TextUploadRequest struct {
	Content   string `json:"content"`
	Filename  string `json:"filename"`
	Extension string `json:"extension"`
	Token     string `json:"token"`
}

// UploadResponse represents an upload response
type UploadResponse struct {
	Success bool   `json:"success"`
	URL     string `json:"url"`
	ID      string `json:"id"`
	Message string `json:"message,omitempty"`
}

// HandleTextUpload handles text upload requests
func HandleTextUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get session ID
	sessionID, err := middleware.GetOrCreateSessionID(r, w)
	if err != nil {
		logger.Error("Failed to get session ID for text upload: %v", err)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Session error",
		})
		return
	}
	logger.Debug("Text upload request from session: %s", sessionID)

	// Parse request
	var req TextUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "Invalid request",
		})
		return
	}

	// Validate upload token
	valid, err := models.ValidateUploadToken(req.Token)
	if err != nil {
		logger.Error("Failed to validate upload token: %v", err)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Server error",
		})
		return
	}
	if !valid {
		logger.Warn("Invalid upload token attempt from IP: %s, Session: %s", r.RemoteAddr, sessionID)
		respondJSON(w, http.StatusForbidden, UploadResponse{
			Success: false,
			Message: "Invalid upload token",
		})
		return
	}

	// Validate
	if req.Content == "" {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "Content cannot be empty",
		})
		return
	}

	// Generate unique filename
	uniqueID := generateUniqueID()
	ext := req.Extension
	if ext == "" {
		ext = "txt"
	}
	storedFilename := uniqueID + "." + ext

	// Create uploads directory if not exists
	uploadsDir := "uploads"
	os.MkdirAll(uploadsDir, 0755)

	// Write file
	filePath := filepath.Join(uploadsDir, storedFilename)
	if err := os.WriteFile(filePath, []byte(req.Content), 0644); err != nil {
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Failed to save file",
		})
		return
	}

	// Save to database
	filename := req.Filename
	if filename == "" {
		filename = generateRandomName() + "." + ext
	} else {
		// Add extension if not already present
		if !strings.HasSuffix(strings.ToLower(filename), "."+ext) {
			filename = filename + "." + ext
		}
	}

	upload := &models.Upload{
		Filename:       filename,
		StoredFilename: storedFilename,
		ContentType:    "text",
		FileExtension:  ext,
		Size:           int64(len(req.Content)),
		SessionID:      sessionID,
		CreatedAt:      time.Now(),
		Views:          0,
	}

	if err := models.CreateUpload(upload); err != nil {
		logger.Error("Failed to save text upload to database: %v", err)
		os.Remove(filePath)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Database error",
		})
		return
	}

	logger.Info("Text upload successful - ID: %s, Size: %d bytes, Extension: %s, Session: %s",
		uniqueID, upload.Size, upload.FileExtension, sessionID)

	respondJSON(w, http.StatusOK, UploadResponse{
		Success: true,
		URL:     "/v/" + uniqueID,
		ID:      uniqueID,
	})
}

// HandleFileUpload handles file upload requests
func HandleFileUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get session ID
	sessionID, err := middleware.GetOrCreateSessionID(r, w)
	if err != nil {
		logger.Error("Failed to get session ID: %v", err)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Session error",
		})
		return
	}
	logger.Debug("File upload request from session: %s", sessionID)

	// Parse multipart form
	maxSize := getMaxFileSize()
	logger.Debug("Max file size: %d bytes", maxSize)
	r.Body = http.MaxBytesReader(w, r.Body, maxSize)

	if err := r.ParseMultipartForm(maxSize); err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "File too large or invalid",
		})
		return
	}

	// Validate upload token
	providedToken := r.FormValue("token")
	valid, err := models.ValidateUploadToken(providedToken)
	if err != nil {
		logger.Error("Failed to validate upload token: %v", err)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Server error",
		})
		return
	}
	if !valid {
		logger.Warn("Invalid upload token attempt from IP: %s, Session: %s", r.RemoteAddr, sessionID)
		respondJSON(w, http.StatusForbidden, UploadResponse{
			Success: false,
			Message: "Invalid upload token",
		})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "No file uploaded",
		})
		return
	}
	defer file.Close()

	// Generate unique filename
	uniqueID := generateUniqueID()
	ext := filepath.Ext(header.Filename)
	storedFilename := uniqueID + ext

	// Create uploads directory if not exists
	uploadsDir := "uploads"
	os.MkdirAll(uploadsDir, 0755)

	// Save file
	filePath := filepath.Join(uploadsDir, storedFilename)
	dst, err := os.Create(filePath)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Failed to save file",
		})
		return
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		os.Remove(filePath)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Failed to save file",
		})
		return
	}

	// Save to database
	upload := &models.Upload{
		Filename:       header.Filename,
		StoredFilename: storedFilename,
		ContentType:    "file",
		FileExtension:  ext,
		Size:           size,
		SessionID:      sessionID,
		CreatedAt:      time.Now(),
		Views:          0,
	}

	if err := models.CreateUpload(upload); err != nil {
		logger.Error("Failed to save file upload to database: %v", err)
		os.Remove(filePath)
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Database error",
		})
		return
	}

	logger.Info("File upload successful - ID: %s, Filename: %s, Size: %d bytes, Session: %s",
		uniqueID, upload.Filename, upload.Size, sessionID)

	respondJSON(w, http.StatusOK, UploadResponse{
		Success: true,
		URL:     "/v/" + uniqueID,
		ID:      uniqueID,
	})
}

// generateUniqueID generates a unique ID for uploads
func generateUniqueID() string {
	bytes := make([]byte, 6)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// generateRandomName generates a random alphabetic name (8 characters)
func generateRandomName() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	bytes := make([]byte, 8)
	rand.Read(bytes)
	for i := range bytes {
		bytes[i] = letters[int(bytes[i])%len(letters)]
	}
	return string(bytes)
}

// getMaxFileSize returns the maximum file size from environment or default
func getMaxFileSize() int64 {
	maxSizeMB := os.Getenv("MAX_FILE_SIZE_MB")
	if maxSizeMB == "" {
		return 100 * 1024 * 1024 // 100MB default
	}

	size, err := strconv.ParseInt(maxSizeMB, 10, 64)
	if err != nil {
		return 100 * 1024 * 1024
	}
	return size * 1024 * 1024
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// HandleMyUploads returns uploads for the current session
func HandleMyUploads(w http.ResponseWriter, r *http.Request) {
	sessionID, err := middleware.GetOrCreateSessionID(r, w)
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	uploads, err := models.GetUploadsBySession(sessionID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if uploads == nil {
		uploads = []*models.Upload{}
	}

	respondJSON(w, http.StatusOK, uploads)
}
