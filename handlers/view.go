package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"uploader/logger"
	"uploader/models"

	"github.com/gorilla/mux"
)

// HandleView displays an uploaded file
func HandleView(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Find the upload in database
	upload, err := findUploadByID(id)
	if err != nil {
		http.Error(w, "Upload not found", http.StatusNotFound)
		return
	}

	// Increment view count
	models.IncrementViews(upload.StoredFilename)
	logger.Debug("Viewing upload: %s (ID: %s)", upload.Filename, id)

	// Read file content
	filePath := filepath.Join("uploads", upload.StoredFilename)
	content, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Determine if we should show syntax highlighting
	isTextFile := upload.ContentType == "text" || isTextExtension(upload.FileExtension)

	// Load and render template
	tmpl, err := template.ParseFiles("templates/view.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Upload":      upload,
		"Content":     string(content),
		"IsTextFile":  isTextFile,
		"RawURL":      "/raw/" + id,
		"DownloadURL": "/download/" + id,
	}

	tmpl.Execute(w, data)
}

// HandleRaw returns raw content
func HandleRaw(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	upload, err := findUploadByID(id)
	if err != nil {
		http.Error(w, "Upload not found", http.StatusNotFound)
		return
	}

	filePath := filepath.Join("uploads", upload.StoredFilename)
	content, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(content)
}

// HandleDownload serves file for download
func HandleDownload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	upload, err := findUploadByID(id)
	if err != nil {
		http.Error(w, "Upload not found", http.StatusNotFound)
		return
	}

	filePath := filepath.Join("uploads", upload.StoredFilename)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", upload.Filename))
	http.ServeFile(w, r, filePath)
}

// findUploadByID finds an upload by its ID (without extension)
func findUploadByID(id string) (*models.Upload, error) {
	// Try to find by matching stored filename prefix
	uploads, err := models.GetAllUploads()
	if err != nil {
		return nil, err
	}

	for _, upload := range uploads {
		storedID := strings.TrimSuffix(upload.StoredFilename, filepath.Ext(upload.StoredFilename))
		if storedID == id {
			return upload, nil
		}
	}

	return nil, fmt.Errorf("upload not found")
}

// isTextExtension checks if the extension is a text-based file
func isTextExtension(ext string) bool {
	textExtensions := []string{
		".txt", ".md", ".markdown", ".json", ".xml", ".html", ".css", ".js",
		".py", ".go", ".java", ".c", ".cpp", ".h", ".hpp", ".rs", ".php",
		".rb", ".sh", ".bash", ".sql", ".yaml", ".yml", ".toml", ".ini",
		".log", ".conf", ".config", ".ts", ".tsx", ".jsx", ".vue", ".svelte",
	}

	ext = strings.ToLower(ext)
	for _, textExt := range textExtensions {
		if ext == textExt {
			return true
		}
	}
	return false
}
