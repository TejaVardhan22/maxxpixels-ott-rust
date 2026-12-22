# Deployment Guide — Ad Server Backend & Nginx Configuration

This guide provides step-by-step instructions on where to copy the Nginx configuration, how to run the Go backend as a background service (using Systemd or Docker), and how to set up Let's Encrypt SSL.

---

## 1. Nginx Setup

### Where to add the file:
1. Copy the Nginx configuration from [nginx.conf](file:///c:/Users/ADMIN/Desktop/adsserver-go/deployments/nginx.conf) to your server's Nginx sites configuration folder:
   - **Ubuntu/Debian**: `/etc/nginx/sites-available/ads.maxxpixels.com`
   - **CentOS/RHEL**: `/etc/nginx/conf.d/ads.maxxpixels.com.conf`

2. If using `sites-available`, enable the configuration by creating a symlink to `sites-enabled`:
   ```bash
   sudo ln -s /etc/nginx/sites-available/ads.maxxpixels.com /etc/nginx/sites-enabled/
   ```

3. Test your Nginx configuration syntax:
   ```bash
   sudo nginx -t
   ```

4. Reload Nginx to apply changes:
   ```bash
   sudo systemctl reload nginx
   ```

### Obtaining Free SSL Certificates (Certbot / Let's Encrypt):
To generate and automatically renew SSL certificates for `ads.maxxpixels.com`:
```bash
sudo apt update
sudo apt install certbot python3-certbot-nginx -y
sudo certbot --nginx -d ads.maxxpixels.com
```

---

## 2. Running the Go Backend

There are two primary ways to run the Go backend service in production: **Systemd Service** (native Linux process) or **Docker Compose** (containerized).

### Option A: Running with Systemd (Recommended for VM Deployments)

1. Build the Go binary for Linux on your build system or server:
   ```bash
   GOOS=linux GOARCH=amd64 go build -o ad-api ./cmd/api
   ```

2. Move the binary and the `web` folder (containing built assets `/dist`) to `/var/www/adserver/`:
   ```bash
   sudo mkdir -p /var/www/adserver
   sudo cp ad-api /var/www/adserver/
   sudo cp -r web /var/www/adserver/
   ```

3. Copy the `.env` file to `/var/www/adserver/.env` and update configuration parameters:
   - Ensure `PORT=18085` (matches the port Nginx is forwarding to).
   - Set `BASE_TRACK_URL=https://ads.maxxpixels.com` so impression/click URLs resolve correctly.

4. Create a Systemd service file at `/etc/systemd/system/adserver.service`:
   ```ini
   [Unit]
   Description=Ad Server API Backend Service
   After=network.target postgresql.service redis.service

   [Service]
   Type=simple
   User=www-data
   WorkingDirectory=/var/www/adserver
   ExecStart=/var/www/adserver/ad-api
   Restart=always
   RestartSec=5
   EnvironmentFile=/var/www/adserver/.env

   [Install]
   WantedBy=multi-user.target
   ```

5. Enable and start the service:
   ```bash
   sudo systemctl daemon-reload
   ```
   ```bash
   sudo systemctl enable adserver
   ```
   ```bash
   sudo systemctl start adserver
   ```

6. Monitor logs:
   ```bash
   journalctl -u adserver -f
   ```

---

### Option B: Running with Docker Compose (Recommended for Containerized Deployments)

1. Use the provided [docker-compose.yml](file:///c:/Users/ADMIN/Desktop/adsserver-go/deployments/docker-compose.yml) configuration.
2. In the `ad-api` service environment section of the file, ensure the following keys are set:
   - `PORT=8080` (you can update Nginx `proxy_pass` to port `8080` or map container port `8080:18085`).
   - `BASE_TRACK_URL=https://ads.maxxpixels.com`
3. Launch the stack:
   ```bash
   docker compose -f deployments/docker-compose.yml up -d --build
   ```
