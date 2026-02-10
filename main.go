package main

import (
	"html/template"
	"net/http"
	"os"
	"uploader/handlers"
	"uploader/logger"
	"uploader/middleware"
	"uploader/models"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	godotenv.Load()

	// Check for CLI subcommands before starting the server
	if len(os.Args) > 1 {
		runCLI(os.Args[1:])
		return
	}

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
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// handleMyUploadsPage serves the my uploads page
func handleMyUploadsPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/mine.html")
	if err != nil {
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
