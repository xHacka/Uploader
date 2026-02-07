package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"

	"github.com/gorilla/sessions"
)

var Store *sessions.CookieStore

// InitSessionStore initializes the session store
func InitSessionStore() {
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		secret = "default-secret-key-change-this-in-production"
	}
	Store = sessions.NewCookieStore([]byte(secret))
	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 30, // 30 days
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// GetSession retrieves or creates a session
func GetSession(r *http.Request) (*sessions.Session, error) {
	return Store.Get(r, "uploader-session")
}

// GetOrCreateSessionID gets or creates a unique session ID
func GetOrCreateSessionID(r *http.Request, w http.ResponseWriter) (string, error) {
	session, err := GetSession(r)
	if err != nil {
		return "", err
	}

	sessionID, ok := session.Values["session_id"].(string)
	if !ok || sessionID == "" {
		sessionID = generateSessionID()
		session.Values["session_id"] = sessionID
		err = session.Save(r, w)
		if err != nil {
			return "", err
		}
	}

	return sessionID, nil
}

// generateSessionID generates a random session ID
func generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// IsAdmin checks if the current session is authenticated as admin
func IsAdmin(r *http.Request) bool {
	session, err := GetSession(r)
	if err != nil {
		return false
	}

	isAdmin, ok := session.Values["is_admin"].(bool)
	return ok && isAdmin
}

// SetAdmin sets the admin status in the session
func SetAdmin(r *http.Request, w http.ResponseWriter, isAdmin bool) error {
	session, err := GetSession(r)
	if err != nil {
		return err
	}

	session.Values["is_admin"] = isAdmin
	return session.Save(r, w)
}

