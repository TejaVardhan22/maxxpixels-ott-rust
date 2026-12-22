#!/bin/bash
set -e

# Deployment directory configuration
APP_DIR="/var/www/adserver"
TEMP_ENV_BAK="/tmp/adserver_env.bak"
SYSTEMD_FILE="/etc/systemd/system/adserver.service"
NGINX_AVAILABLE="/etc/nginx/sites-available/ads.maxxpixels.com"
NGINX_ENABLED="/etc/nginx/sites-enabled/ads.maxxpixels.com"

echo "============================================="
echo "Starting deployment for ads.maxxpixels.com..."
echo "============================================="

# 1. Build Go Backend Binaries
echo "=> Compiling Go backend binaries..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ad-api ./cmd/api
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ad-worker ./cmd/worker

# 2. Build React Dashboards
echo "=> Configuring directory permissions for npm..."
# Ensure dropped-privilege npm processes can traverse the directory
chmod 755 . || true
chmod 755 /var/www /var/www/adserver || true

echo "=> Building admin dashboard..."
cd web/admin-dashboard
chmod -R 755 .
npm install
npm run build
cd ../..

echo "=> Building owners dashboard..."
cd web/ads-owners
chmod -R 755 .
npm install
npm run build
cd ../..

# 3. Prepare deployment directory
echo "=> Configuring target directories..."
sudo mkdir -p "$APP_DIR"

# Backup existing .env file
if [ -f "$APP_DIR/.env" ]; then
    echo "=> Backing up existing .env configuration..."
    cp "$APP_DIR/.env" "$TEMP_ENV_BAK"
fi

# 4. Copy new code and assets
CURRENT_DIR=$(readlink -f .)
TARGET_DIR=$(readlink -f "$APP_DIR")
if [ "$CURRENT_DIR" != "$TARGET_DIR" ]; then
    echo "=> Deploying assets to $APP_DIR..."
    sudo cp ad-api "$APP_DIR/"
    sudo cp ad-worker "$APP_DIR/"
    sudo rm -rf "$APP_DIR/web"
    sudo cp -r web "$APP_DIR/"
else
    echo "=> Running inside target directory $APP_DIR. Skipping asset self-copy."
fi

# Restore .env backup or write a default if it's the first install
if [ -f "$TEMP_ENV_BAK" ]; then
    echo "=> Restoring .env configuration..."
    sudo cp "$TEMP_ENV_BAK" "$APP_DIR/.env"
    rm -f "$TEMP_ENV_BAK"
else
    echo "=> Creating default .env configuration (first time deployment)..."
    sudo cp .env.example "$APP_DIR/.env"
    # Seed default base track URL
    sudo sed -i 's|BASE_TRACK_URL=.*|BASE_TRACK_URL=https://ads.maxxpixels.com|g' "$APP_DIR/.env"
    sudo sed -i 's|PORT=.*|PORT=18085|g' "$APP_DIR/.env"
fi

# 5. Secure files and directories ownership
echo "=> Setting folder permissions..."
sudo chown -R www-data:www-data "$APP_DIR"
sudo chmod 750 "$APP_DIR"
sudo chmod 600 "$APP_DIR/.env"
sudo chmod +x "$APP_DIR/ad-api" "$APP_DIR/ad-worker"

# 6. Configure Systemd service
if [ ! -f "$SYSTEMD_FILE" ]; then
    echo "=> Creating systemd service file..."
    sudo tee "$SYSTEMD_FILE" > /dev/null <<EOF
[Unit]
Description=Ad Server API Backend Service
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=www-data
WorkingDirectory=$APP_DIR
ExecStart=$APP_DIR/ad-api
Restart=always
RestartSec=5
EnvironmentFile=$APP_DIR/.env

[Install]
WantedBy=multi-user.target
EOF
fi

# Reload systemd and restart backend
echo "=> Reloading systemd daemon and restarting adserver service..."
sudo systemctl daemon-reload
sudo systemctl enable adserver
sudo systemctl restart adserver

# 7. Configure Nginx
echo "=> Deploying Nginx configurations..."
sudo cp deployments/nginx.conf "$NGINX_AVAILABLE"

# Enable configuration via symlink if not already enabled
if [ ! -f "$NGINX_ENABLED" ]; then
    sudo ln -s "$NGINX_AVAILABLE" "$NGINX_ENABLED"
fi

# Test Nginx and reload
echo "=> Validating and reloading Nginx..."
sudo nginx -t
sudo systemctl reload nginx

echo "============================================="
echo "Deployment successful! Service is running."
echo "============================================="
