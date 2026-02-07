# Uploader - Lightweight Pastebin Application

A modern, lightweight pastebin-like application built with Go and Tailwind CSS. Upload text, code, or files and get shareable links instantly.

## Features

- 📝 **Text Upload** - Upload text/code with syntax highlighting support
- 📁 **File Upload** - Drag & drop file uploads with progress tracking
- 🎨 **Modern UI** - Beautiful interface powered by Tailwind CSS
- 🔒 **Session-based Tracking** - Users can view their uploads without registration
- 🛡️ **Upload Token Protection** - Bot protection with admin-managed upload tokens (random or custom)
- 👮 **Admin Panel** - Manage uploads, view statistics, delete files, and generate tokens
- ⚡ **Fast & Lightweight** - Built with Go for optimal performance
- 🚀 **Production Ready** - Includes systemd service and nginx configuration

## Table of Contents

- [Quick Start](#quick-start)
- [Setup & Installation](#setup--installation)
- [Configuration](#configuration)
- [Upload Token Security](#upload-token-security)
- [Admin Access](#admin-access)
- [Production Deployment](#production-deployment)
- [Project Structure](#project-structure)
- [API Endpoints](#api-endpoints)
- [Security Features](#security-features)

## Quick Start

**For Development:**

```bash
# 1. Clone repository
git clone <your-repo-url>
cd uploader

# 2. Install dependencies
go mod download

# 3. Setup configuration
cp .env.example .env
# Edit .env with your settings

# 4. Run
go run main.go
```

Visit `http://localhost:8080`

---

## Setup & Installation

### Prerequisites

- **Go 1.21 or higher**
- **No CGO required** - Uses pure Go SQLite implementation
- **Optional for production:**
  - Nginx (reverse proxy)
  - Systemd (service management)

### Step 1: Install Go

**Windows:**
Download from [golang.org](https://golang.org/dl/)

**Linux (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install golang-go
```

**Verify installation:**
```bash
go version
```

### Step 2: Download & Setup

```bash
# Clone or download the project
cd /path/to/uploader

# Install dependencies
go mod download
```

### Step 3: Configure Environment

```bash
# Copy example config
cp .env.example .env

# Edit configuration
nano .env
```

**Required settings to change:**
```env
# Generate a secure session secret (32+ characters)
SESSION_SECRET=your-random-secret-key-change-this

# Set a strong admin password
ADMIN_PASSWORD=your-secure-password-here

# Optional: Adjust other settings
PORT=8080
MAX_FILE_SIZE_MB=100
DB_PATH=uploader.db
LOG_LEVEL=INFO
```

**Generate secure session secret:**
```bash
# Linux/Mac
openssl rand -base64 32

# Windows (PowerShell)
-join ((65..90) + (97..122) + (48..57) | Get-Random -Count 32 | % {[char]$_})
```

### Step 4: Build

```bash
# Linux/Mac
go build -o uploader

# Windows
go build -o uploader.exe
```

### Step 5: Run

**Development mode:**
```bash
go run main.go
```

**Using startup scripts:**

Linux/Mac:
```bash
chmod +x start.sh
./start.sh
```

Windows:
```cmd
start.bat
```

**Direct execution:**
```bash
# Linux/Mac
./uploader

# Windows
uploader.exe
```

### Step 6: Access

Open your browser and visit:
```
http://localhost:8080
```

**Admin panel:**
```
http://localhost:8080/admin/login
```

---

## Configuration

The application can be configured using a `.env` file in the project root. Copy `.env.example` to `.env` and modify the values:

| Variable | Description | Default |
|----------|-------------|---------|
| `SESSION_SECRET` | Secret key for session encryption | `default-secret-key-change-this-in-production` |
| `ADMIN_PASSWORD` | Password for admin access | `admin123` |
| `PORT` | Port to run the server on | `8080` |
| `MAX_FILE_SIZE_MB` | Maximum file upload size in MB | `100` |
| `DB_PATH` | Path to SQLite database file | `uploader.db` |
| `LOG_LEVEL` | Logging verbosity (DEBUG, INFO, WARN, ERROR) | `INFO` |

## Upload Token Security

To prevent bots from filling your storage, the application uses an upload token system:

### Token Options

**1. Generate Random Token (32 characters, secure)**
- Go to admin panel → Click "Generate Random Token"
- Cryptographically secure token
- Example: `a1b2c3d4e5f6789012345678abcdef01`

**2. Set Custom Token (any format, convenient)**
- Enter your preferred token in the custom field
- Can be short and memorable
- Examples: `upload2024`, `myteam`, `secret123`

### How It Works

1. **Generate Token** - Create random or custom token in admin panel
2. **Share Token** - Give the token to authorized users
3. **Auto-Save** - Token saves in browser localStorage after first successful upload
4. **No Token = Open Access** - If no token is set, anyone can upload (useful for testing)

The upload token field appears on both text and file upload forms. Once entered successfully, it's remembered for future uploads on that device/browser.

## Admin Access

To access the admin panel:

1. Navigate to `/admin/login`
2. Enter the admin password (default: `admin123`)
3. View all uploads, statistics, manage files, and generate upload tokens

**Features:**
- View and filter all uploads
- Generate and manage upload tokens
- Delete uploads
- View statistics (total uploads, size, views)
- Sort and search functionality

**Important:** Change the default admin password in production!

## Project Structure

```
uploader/
├── main.go              # Application entry point
├── handlers/            # HTTP request handlers
│   ├── upload.go       # Text & file upload handlers
│   ├── view.go         # View uploaded content
│   ├── admin.go        # Admin panel handlers
│   └── auth.go         # Admin authentication
├── models/              # Data models and database
│   ├── upload.go       # Upload data structures
│   └── db.go           # Database operations
├── middleware/          # HTTP middleware
│   ├── session.go      # Session management
│   └── admin.go        # Admin auth middleware
├── templates/           # HTML templates
│   ├── index.html      # Main upload page
│   ├── view.html       # View single upload
│   ├── my-uploads.html # User's session uploads
│   ├── admin.html      # Admin dashboard
│   └── login.html      # Admin login
└── uploads/             # Uploaded files (auto-created)
```

## API Endpoints

### Public Endpoints
- `GET /` - Main upload page
- `POST /upload/text` - Upload text/code
- `POST /upload/file` - Upload file
- `GET /v/{id}` - View uploaded content
- `GET /raw/{id}` - Get raw content
- `GET /download/{id}` - Download file
- `GET /mine` - View user's uploads page
- `GET /api/mine` - Get user's uploads (JSON)

### Admin Endpoints
- `GET /admin/login` - Admin login page
- `POST /admin/login` - Admin login
- `GET /admin/logout` - Admin logout
- `GET /admin/dashboard` - Admin dashboard (requires auth)
- `POST /admin/delete/{id}` - Delete upload (requires auth)
- `GET /admin/token` - Get current upload token (requires auth)
- `POST /admin/token/generate` - Generate new upload token (requires auth)

## Features Explained

### Text Upload
- Supports multiple file extensions (txt, md, py, js, go, java, c, cpp, html, css, json, xml, sql, sh, yaml, rs, etc.)
- Syntax highlighting for code viewing
- Raw text view and copy functionality

### File Upload
- Drag & drop interface
- Upload progress bar
- Supports any file type
- Direct download option

### Session Management
- Browser-based sessions (no login required)
- Users can view all their uploads from the current session
- Persists for 30 days

### Admin Panel
- View all uploads in a sortable table
- Statistics dashboard:
  - Total uploads
  - Total storage size
  - Uploads today
  - Total views
- Delete functionality

## Security Features

- **Upload Token Protection** - Prevent unauthorized uploads with admin-managed tokens
- **Session-based Authentication** - Secure cookies for session management
- **Admin Password Protection** - Secure admin panel access
- **File Size Limits** - Configurable maximum file size
- **Secure File Storage** - Files stored with unique IDs
- **View Counting** - Track file access
- **SQL Injection Prevention** - Parameterized queries throughout
- **Security Logging** - Failed token attempts logged with IP and session

## Production Deployment

### Using Systemd (Linux)

1. **Build the application:**
```bash
go build -o uploader
```

2. **Copy systemd service file:**
```bash
sudo cp uploader.service.example /etc/systemd/system/uploader.service
```

3. **Edit service file with your paths:**
```bash
sudo nano /etc/systemd/system/uploader.service
```

Change these lines:
```ini
User=your-user
Group=your-group
WorkingDirectory=/path/to/uploader
ExecStart=/path/to/uploader/uploader
EnvironmentFile=/path/to/uploader/.env
ReadWritePaths=/path/to/uploader/uploads /path/to/uploader
```

4. **Enable and start service:**
```bash
sudo systemctl daemon-reload
sudo systemctl enable uploader
sudo systemctl start uploader
sudo systemctl status uploader
```

5. **View logs:**
```bash
sudo journalctl -u uploader -f
```

### Using Nginx as Reverse Proxy

1. **Copy nginx configuration:**
```bash
sudo cp nginx.conf.example /etc/nginx/sites-available/uploader
```

2. **Edit configuration:**
```bash
sudo nano /etc/nginx/sites-available/uploader
```

Change:
```nginx
server_name your-domain.com;  # Your domain
ssl_certificate /path/to/cert.pem;  # SSL cert path
ssl_certificate_key /path/to/key.pem;  # SSL key path
```

3. **Enable site:**
```bash
sudo ln -s /etc/nginx/sites-available/uploader /etc/nginx/sites-enabled/
sudo nginx -t  # Test configuration
sudo systemctl restart nginx
```

4. **Setup SSL with Let's Encrypt (recommended):**
```bash
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d your-domain.com
```

### Firewall Configuration

```bash
# Allow HTTP and HTTPS
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# If running without nginx (direct access)
sudo ufw allow 8080/tcp

# Enable firewall
sudo ufw enable
```

### Security Checklist

- [ ] Change default `ADMIN_PASSWORD` in `.env`
- [ ] Set strong `SESSION_SECRET` (32+ characters)
- [ ] Generate upload token in admin panel
- [ ] Setup HTTPS with valid SSL certificate
- [ ] Configure firewall rules
- [ ] Set appropriate file permissions (`chmod 600 .env`)
- [ ] Regular database backups
- [ ] Monitor logs for suspicious activity
- [ ] Keep Go and dependencies updated

### Backup & Maintenance

**Backup database:**
```bash
# Create backup
cp uploader.db uploader.db.backup-$(date +%Y%m%d)

# Or use systemd timer for automatic backups
sudo systemctl enable --now backup-uploader.timer
```

**Backup uploads:**
```bash
tar -czf uploads-backup-$(date +%Y%m%d).tar.gz uploads/
```

**Log rotation:**
```bash
# Nginx logs rotate automatically
# Application logs via journald:
sudo journalctl --vacuum-time=30d  # Keep 30 days
```

**Update application:**
```bash
git pull
go build -o uploader
sudo systemctl restart uploader
```

---

## Technology Stack

- **Backend:** Go 1.21+
- **Router:** Gorilla Mux
- **Database:** SQLite (modernc.org/sqlite - pure Go, no CGO required)
- **Sessions:** Gorilla Sessions
- **Frontend:** HTML5, Tailwind CSS (CDN), Vanilla JavaScript
- **Syntax Highlighting:** Highlight.js
- **Deployment:** Systemd, Nginx

## Development

To contribute or modify:

1. Make your changes
2. Test locally with `go run main.go`
3. Build with `go build`
4. Test the binary

## Troubleshooting

**Build fails with CGO errors:**
- Solution: We use `modernc.org/sqlite` which doesn't require CGO

**Port already in use:**
```bash
# Find process using port
sudo lsof -i :8080
# Kill process or change PORT in .env
```

**Permission denied on uploads directory:**
```bash
chown your-user:your-group uploads/
sudo chmod 755 uploader
sudo chmod 644 uploader/*.db
sudo chmod 755 uploader/uploads
```

**Can't access admin panel:**
- Check `ADMIN_PASSWORD` in `.env`
- Clear browser cookies/cache
- Check application logs

**Uploads fail with token error:**
- Generate token in admin panel
- Check browser console for errors
- Verify token is saved in localStorage

