# Quick Deployment Guide

This is a condensed deployment guide. For full details, see [README.md](README.md).

## Local Development

```bash
# 1. Setup
cp .env.example .env
# Change SESSION_SECRET and ADMIN_PASSWORD
nano .env  

# 2. Run
go run main.go

# Visit: http://localhost:8080
```

---

## Production Deployment on Linux

### 1. Build Application

```bash
cd /var/www/uploader  # or your preferred location
go build -o uploader
```

### 2. Setup Systemd Service

```bash
# Copy and edit service file
sudo cp uploader.service.example /etc/systemd/system/uploader.service
sudo nano /etc/systemd/system/uploader.service
```

Update these fields in the service file:
- `User=www-data` → your user
- `Group=www-data` → your group  
- `WorkingDirectory=/path/to/uploader` → actual path
- `ExecStart=/path/to/uploader/uploader` → actual path
- `EnvironmentFile=/path/to/uploader/.env` → actual path
- `ReadWritePaths=/path/to/uploader/uploads /path/to/uploader` → actual paths

```bash
# Start service
sudo systemctl daemon-reload
sudo systemctl enable uploader
sudo systemctl start uploader
sudo systemctl status uploader
```

### 3. Setup Nginx Reverse Proxy

```bash
# Copy and edit nginx config
sudo cp nginx.conf.example /etc/nginx/sites-available/uploader
sudo nano /etc/nginx/sites-available/uploader
```

Update:
- `server_name your-domain.com;` → your actual domain

For SSL (Let's Encrypt):
```bash
# Remove or comment out SSL section initially
# Enable site
sudo ln -s /etc/nginx/sites-available/uploader /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# Install SSL certificate
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d your-domain.com

# Certbot will automatically configure SSL in nginx
```

### 4. Configure Firewall

```bash
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

### 5. Final Checks

```bash
# Check service status
sudo systemctl status uploader

# Check logs
sudo journalctl -u uploader -f

# Check nginx
sudo nginx -t
sudo systemctl status nginx

# Test application
curl -I https://your-domain.com
```

---

## Post-Deployment

### Generate Upload Token
1. Visit `https://your-domain.com/admin/login`
2. Login with your admin password
3. Click "Generate Random Token" or set a custom one
4. Share token with authorized users

### Verify Security
- [ ] `.env` has secure passwords
- [ ] Upload token is active
- [ ] HTTPS is working
- [ ] Firewall is configured
- [ ] Service starts on boot

---

## Common Commands

```bash
# View logs
sudo journalctl -u uploader -f

# Restart service
sudo systemctl restart uploader

# Update application
cd /var/www/uploader
git pull
go build -o uploader
sudo systemctl restart uploader

# Check nginx config
sudo nginx -t

# Reload nginx
sudo systemctl reload nginx

# View nginx logs
sudo tail -f /var/log/nginx/uploader_access.log
sudo tail -f /var/log/nginx/uploader_error.log
```

---

## Troubleshooting

**Service won't start:**
```bash
sudo journalctl -u uploader -n 50
# Check file permissions, paths in service file
```

**502 Bad Gateway (nginx):**
```bash
# Check if uploader service is running
sudo systemctl status uploader
# Check if it's listening on port 8080
sudo netstat -tlnp | grep 8080
```

**Permission errors:**
```bash
# Fix uploads directory
sudo chown -R www-data:www-data /var/www/uploader/uploads
sudo chmod 755 /var/www/uploader/uploads

# Fix .env permissions
sudo chmod 600 /var/www/uploader/.env
```

**Can't upload files:**
- Check `MAX_FILE_SIZE_MB` in `.env`
- Check `client_max_body_size` in nginx config
- Verify upload token is set and correct

---

## Performance Tuning

**For high traffic:**

1. **Increase nginx worker connections:**
```nginx
# /etc/nginx/nginx.conf
worker_processes auto;
events {
    worker_connections 2048;
}
```

2. **Enable gzip compression:**
```nginx
# In nginx server block
gzip on;
gzip_types text/plain text/css application/json application/javascript;
```

3. **Add caching headers:** (already in nginx.conf.example)

4. **Monitor resource usage:**
```bash
htop
sudo systemctl status uploader
```

---

For complete documentation, see [README.md](README.md)

