package handlers

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"uploader/config"
	"uploader/logger"
	"uploader/middleware"
)

// HandleAdminLogin displays the admin login page
func HandleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Check if already logged in
		if middleware.IsAdmin(r) {
			http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
			return
		}

		tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "login.html"))
		if err != nil {
			logger.Error("Template error (login): %v", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		r.ParseForm()
		password := r.FormValue("password")

		adminPassword := os.Getenv("ADMIN_PASSWORD")
		if adminPassword == "" {
			adminPassword = "admin123"
		}

		if password == adminPassword {
			err := middleware.SetAdmin(r, w, true)
			if err != nil {
				logger.Error("Failed to set admin session: %v", err)
				http.Error(w, "Session error", http.StatusInternalServerError)
				return
			}
			logger.Info("Admin login successful from IP: %s", r.RemoteAddr)
			http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
			return
		}

		logger.Warn("Failed admin login attempt from IP: %s", r.RemoteAddr)

		// Login failed
		tmpl, err := template.ParseFiles(filepath.Join(config.TemplateDir, "login.html"))
		if err != nil {
			logger.Error("Template error (login): %v", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, map[string]interface{}{
			"Error": "Invalid password",
		})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// HandleAdminLogout logs out the admin
func HandleAdminLogout(w http.ResponseWriter, r *http.Request) {
	middleware.SetAdmin(r, w, false)
	logger.Info("Admin logout from IP: %s", r.RemoteAddr)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
