package main

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"uploader/config"
	"uploader/handlers"
	"uploader/logger"
	"uploader/middleware"
	"uploader/models"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func init() {
	if d := os.Getenv("TEMPLATE_DIR"); d != "" {
		config.TemplateDir = d
		return
	}
	if execPath, err := os.Executable(); err == nil {
		execDir := filepath.Dir(execPath)
		if !strings.Contains(execDir, "go-build") {
			config.TemplateDir = filepath.Join(execDir, "templates")
			return
		}
	}
	config.TemplateDir = "templates"
}

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	godotenv.Load()

	// Check for CLI subcommands (upload, help) before starting the server
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "upload", "u", "help", "--help", "-h":
			runCLI(os.Args[1:])
			return
		}
	}

	// Parse server flags (e.g. --token)
	serverFlags := parseServerArgs(os.Args[1:])

	// Initialize logger with configured level
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}
	logger.Init(logLevel)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "uploader.db"
	}
	logger.Info("Initializing database: %s", dbPath)
	if err := models.InitDB(dbPath); err != nil {
		logger.Fatal("Failed to initialize database: %v", err)
	}
	logger.Info("Database initialized successfully")

	// Set upload token if provided via CLI flag or env
	if tokenFlag := serverFlags["token"]; tokenFlag != "" {
		if err := models.SetUploadToken(tokenFlag); err != nil {
			logger.Fatal("Failed to set upload token: %v", err)
		}
		logger.Info("Upload token set from CLI flag")
	} else if envToken := os.Getenv("UPLOAD_TOKEN"); envToken != "" {
		if err := models.SetUploadToken(envToken); err != nil {
			logger.Fatal("Failed to set upload token: %v", err)
		}
		logger.Info("Upload token set from UPLOAD_TOKEN env")
	}

	// Initialize session store
	middleware.InitSessionStore()
	logger.Info("Session store initialized")

	// Create uploads directory
	if err := os.MkdirAll("uploads", 0755); err != nil {
		logger.Fatal("Failed to create uploads directory: %v", err)
	}

	// Setup router
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/", handleIndex).Methods("GET")
	r.HandleFunc("/mine", handleMyUploadsPage).Methods("GET")
	r.HandleFunc("/upload/text", handlers.HandleTextUpload).Methods("POST")
	r.HandleFunc("/upload/file", handlers.HandleFileUpload).Methods("POST")
	r.HandleFunc("/v/{id}", handlers.HandleView).Methods("GET")
	r.HandleFunc("/raw/{id}", handlers.HandleRaw).Methods("GET")
	r.HandleFunc("/embed/{id}", handlers.HandleEmbed).Methods("GET")
	r.HandleFunc("/download/{id}", handlers.HandleDownload).Methods("GET")
	r.HandleFunc("/api/mine", handlers.HandleMyUploads).Methods("GET")

	// Admin routes
	r.HandleFunc("/admin/login", handlers.HandleAdminLogin).Methods("GET", "POST")
	r.HandleFunc("/admin/logout", handlers.HandleAdminLogout).Methods("GET")
	r.HandleFunc("/admin/dashboard", middleware.RequireAdmin(handlers.HandleAdminDashboard)).Methods("GET")
	r.HandleFunc("/admin/delete/{id}", middleware.RequireAdmin(handlers.HandleAdminDelete)).Methods("POST")
	r.HandleFunc("/admin/token", middleware.RequireAdmin(handlers.HandleGetToken)).Methods("GET")
	r.HandleFunc("/admin/token/generate", middleware.RequireAdmin(handlers.HandleGenerateToken)).Methods("POST")
	r.HandleFunc("/admin/token/set", middleware.RequireAdmin(handlers.HandleSetCustomToken)).Methods("POST")

	// Start server
	logger.Info("=================================================")
	logger.Info("Server starting on http://localhost:%s", port)
	logger.Info("Admin password: %s", getAdminPassword())
	logger.Info("Upload token: %s", getUploadTokenDisplay())
	logger.Info("Max file size: %s MB", getMaxFileSizeMB())
	logger.Info("=================================================")

	if err := http.ListenAndServe(":"+port, r); err != nil {
		logger.Fatal("Server failed: %v", err)
	}
}

// getMaxFileSizeMB returns the max file size configuration
func getMaxFileSizeMB() string {
	maxSize := os.Getenv("MAX_FILE_SIZE_MB")
	if maxSize == "" {
		return "100"
	}
	return maxSize
}

// handleIndex serves the main upload page
func handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "index.html"))
	if err != nil {
		logger.Error("Template error (index): %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// handleMyUploadsPage serves the my uploads page
func handleMyUploadsPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "mine.html"))
	if err != nil {
		logger.Error("Template error (mine): %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// getAdminPassword returns the admin password from environment or default
func getAdminPassword() string {
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		return "admin123 (default)"
	}
	return password
}

// getUploadTokenDisplay returns the current upload token for display at startup
func getUploadTokenDisplay() string {
	token, err := models.GetUploadToken()
	if err != nil || token == "" {
		return "(not set - all uploads allowed)"
	}
	return token
}

// parseServerArgs parses server-level flags like --token from CLI args
func parseServerArgs(args []string) map[string]string {
	flags := make(map[string]string)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case (arg == "--token" || arg == "-t") && i+1 < len(args):
			flags["token"] = args[i+1]
			i++
		case strings.HasPrefix(arg, "--token="):
			flags["token"] = strings.TrimPrefix(arg, "--token=")
		case strings.HasPrefix(arg, "-t="):
			flags["token"] = strings.TrimPrefix(arg, "-t=")
		}
	}
	return flags
}
