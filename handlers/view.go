package handlers

import (
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
	"uploader/config"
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

	// Determine file type for display
	ext := strings.ToLower(upload.FileExtension)
	isTextFile := upload.ContentType == "text" || isTextExtension(ext)
	isImage := isImageExtension(ext)
	isVideo := isVideoExtension(ext)
	isAudio := isAudioExtension(ext)
	isPDF := ext == ".pdf"

	// If not recognized as any known type, check if content is printable text
	if !isTextFile && !isImage && !isVideo && !isAudio && !isPDF {
		if isPrintableContent(content) {
			isTextFile = true
		}
	}

	// Get MIME type for embed
	mimeType := getMimeType(ext)

	// Load and render template
	tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "view.html"))
	if err != nil {
		logger.Error("Template error (view): %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Upload":      upload,
		"Content":     string(content),
		"IsTextFile":  isTextFile,
		"IsImageFile": isImage,
		"IsVideoFile": isVideo,
		"IsAudioFile": isAudio,
		"IsPDFFile":   isPDF,
		"MimeType":    mimeType,
		"RawURL":      "/raw/" + id,
		"DownloadURL": "/download/" + id,
		"EmbedURL":    "/embed/" + id,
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

// HandleEmbed serves a file inline with the correct MIME type (for image/video/audio/pdf preview)
func HandleEmbed(w http.ResponseWriter, r *http.Request) {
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

	// Serve inline (no Content-Disposition: attachment)
	mimeType := getMimeType(strings.ToLower(upload.FileExtension))
	if mimeType != "" {
		w.Header().Set("Content-Type", mimeType)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", upload.Filename))
	http.ServeFile(w, r, filePath)
}

// isTextExtension checks if the extension is a text-based file
func isTextExtension(ext string) bool {
	textExtensions := []string{
		".txt", ".md", ".markdown", ".json", ".xml", ".html", ".css", ".js",
		".py", ".go", ".java", ".c", ".cpp", ".h", ".hpp", ".rs", ".php",
		".rb", ".sh", ".bash", ".sql", ".yaml", ".yml", ".toml", ".ini",
		".log", ".conf", ".config", ".ts", ".tsx", ".jsx", ".vue", ".svelte",
		".csv", ".env", ".gitignore", ".dockerignore", ".makefile", ".cmake",
		".gradle", ".properties", ".bat", ".cmd", ".ps1", ".psm1",
		".r", ".scala", ".kt", ".swift", ".m", ".mm", ".pl", ".pm",
		".lua", ".zig", ".nim", ".dart", ".ex", ".exs", ".erl", ".hs",
		".clj", ".cljs", ".lisp", ".el", ".vim", ".fish", ".zsh",
		".tf", ".hcl", ".proto", ".graphql", ".gql", ".prisma",
	}

	ext = strings.ToLower(ext)
	for _, textExt := range textExtensions {
		if ext == textExt {
			return true
		}
	}
	return false
}

// isImageExtension checks if the extension is an image file
func isImageExtension(ext string) bool {
	imageExtensions := []string{
		".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".ico",
		".tiff", ".tif", ".avif",
	}
	for _, imgExt := range imageExtensions {
		if ext == imgExt {
			return true
		}
	}
	return false
}

// isVideoExtension checks if the extension is a video file
func isVideoExtension(ext string) bool {
	videoExtensions := []string{
		".mp4", ".webm", ".ogg", ".ogv", ".mov", ".avi", ".mkv",
	}
	for _, vidExt := range videoExtensions {
		if ext == vidExt {
			return true
		}
	}
	return false
}

// isAudioExtension checks if the extension is an audio file
func isAudioExtension(ext string) bool {
	audioExtensions := []string{
		".mp3", ".wav", ".ogg", ".oga", ".flac", ".aac", ".m4a", ".wma", ".opus",
	}
	for _, audExt := range audioExtensions {
		if ext == audExt {
			return true
		}
	}
	return false
}

// isPrintableContent checks if file content is valid UTF-8 and mostly printable text
func isPrintableContent(data []byte) bool {
	// Check up to 8KB
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}

	if len(sample) == 0 {
		return true
	}

	// Must be valid UTF-8
	if !utf8.Valid(sample) {
		return false
	}

	// Check that content is mostly printable
	nonPrintable := 0
	total := 0
	for _, r := range string(sample) {
		total++
		if !unicode.IsPrint(r) && r != '\n' && r != '\r' && r != '\t' {
			nonPrintable++
		}
	}

	if total == 0 {
		return true
	}

	// Allow up to 2% non-printable characters (for occasional control chars)
	return float64(nonPrintable)/float64(total) < 0.02
}

// getMimeType returns the MIME type for a given file extension
func getMimeType(ext string) string {
	// Try Go's built-in MIME type detection first
	mimeType := mime.TypeByExtension(ext)
	if mimeType != "" {
		return mimeType
	}

	// Fallback for common types not always in the registry
	fallbacks := map[string]string{
		".svg":  "image/svg+xml",
		".webp": "image/webp",
		".avif": "image/avif",
		".opus": "audio/opus",
		".flac": "audio/flac",
		".mkv":  "video/x-matroska",
		".mov":  "video/quicktime",
	}
	if ft, ok := fallbacks[ext]; ok {
		return ft
	}

	return "application/octet-stream"
}
