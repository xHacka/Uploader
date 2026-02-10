package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"uploader/config"
	"uploader/logger"
	"uploader/models"

	"github.com/gorilla/mux"
)

// HandleAdminDashboard displays the admin dashboard
func HandleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	// Get all uploads
	uploads, err := models.GetAllUploads()
	if err != nil {
		http.Error(w, "Database error while getting uploads", http.StatusInternalServerError)
		return
	}

	// Get stats
	stats, err := models.GetStats()
	if err != nil {
		http.Error(w, "Database error while getting statistics", http.StatusInternalServerError)
		return
	}

	// Load template
	tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "admin.html"))
	if err != nil {
		logger.Error("Template error (admin): %v", err)
		http.Error(w, "Template parsing error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Uploads": uploads,
		"Stats":   stats,
	}

	tmpl.Execute(w, data)
}

// HandleAdminDelete deletes an upload
func HandleAdminDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get upload info to delete the file
	targetUpload, err := models.GetUploadByID(id)
	if err != nil {
		http.Error(w, "Upload not found", http.StatusNotFound)
		return
	}

	// Delete file from filesystem
	filePath := filepath.Join("uploads", targetUpload.StoredFilename)
	os.Remove(filePath)

	// Delete from database
	if err := models.DeleteUpload(id); err != nil {
		logger.Error("Failed to delete upload from database (ID: %d): %v", id, err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	logger.Info("Admin deleted upload - ID: %d, Filename: %s", id, targetUpload.Filename)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true}`)
}
