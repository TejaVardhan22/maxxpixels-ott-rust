# deploy-remote.ps1
# Run this from Windows PowerShell to build locally and deploy to your Linux server.

$ErrorActionPreference = "Stop"

# Configurations
$RemoteUser = "root"
$RemoteHost = "srv1846116" # Update this to your server IP if hostname changes
$TargetDir = "/var/www/adserver"

echo "=========================================================="
echo " Starting remote deployment for ads.maxxpixels.com...      "
echo "=========================================================="

# 1. Cross-compile Go backend binaries for Linux
echo "=> Cross-compiling Go backend for Linux (amd64)..."
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -o ad-api-linux ./cmd/api
go build -o ad-worker-linux ./cmd/worker

# Reset env variables
Remove-Item Env:\GOOS
Remove-Item Env:\GOARCH
Remove-Item Env:\CGO_ENABLED

# 2. Build React Dashboards locally
echo "=> Building admin dashboard..."
Set-Location web/admin-dashboard
cmd.exe /c "npm run build"
Set-Location ../..

echo "=> Building owners dashboard..."
Set-Location web/ads-owners
cmd.exe /c "npm run build"
Set-Location ../..

# 3. Create a temporary folder to package deployment files
echo "=> Packaging files..."
$PackDir = New-Item -Path "deploy-package" -ItemType Directory -Force
Copy-Item ad-api-linux -Destination "$PackDir/ad-api"
Copy-Item ad-worker-linux -Destination "$PackDir/ad-worker"
Copy-Item -Path "web" -Destination "$PackDir/" -Recurse -Container
Copy-Item -Path "deployments/nginx.conf" -Destination "$PackDir/"
Copy-Item -Path ".env.example" -Destination "$PackDir/.env.example"

# 4. Upload files to the server via SCP
echo "=> Uploading files to $RemoteUser@$RemoteHost:/tmp/adserver-deploy..."
# Create remote temp directory
ssh "$RemoteUser@$RemoteHost" "mkdir -p /tmp/adserver-deploy"
# Transfer package contents
scp -r "$PackDir/*" "$RemoteUser@$RemoteHost:/tmp/adserver-deploy/"

# Cleanup local package folder
Remove-Item -Path $PackDir -Recurse -Force
Remove-Item ad-api-linux -Force
Remove-Item ad-worker-linux -Force

# 5. Run remote installation script over SSH
echo "=> Running remote configuration on server..."
$RemoteCommand = @"
set -e
APP_DIR="$TargetDir"
TEMP_DEPLOY="/tmp/adserver-deploy"
SYSTEMD_FILE="/etc/systemd/system/adserver.service"
NGINX_AVAILABLE="/etc/nginx/sites-available/ads.maxxpixels.com"
NGINX_ENABLED="/etc/nginx/sites-enabled/ads.maxxpixels.com"

# Prepare target directory
mkdir -p "\$APP_DIR"

# Backup .env if it exists
if [ -f "\$APP_DIR/.env" ]; then
    cp "\$APP_DIR/.env" "/tmp/adserver_env.bak"
fi

# Move files into place
cp "\$TEMP_DEPLOY/ad-api" "\$APP_DIR/"
cp "\$TEMP_DEPLOY/ad-worker" "\$APP_DIR/"
rm -rf "\$APP_DIR/web"
cp -r "\$TEMP_DEPLOY/web" "\$APP_DIR/"

# Restore or create .env
if [ -f "/tmp/adserver_env.bak" ]; then
    cp "/tmp/adserver_env.bak" "\$APP_DIR/.env"
    rm -f "/tmp/adserver_env.bak"
else
    cp "\$TEMP_DEPLOY/.env.example" "\$APP_DIR/.env"
    sed -i 's|BASE_TRACK_URL=.*|BASE_TRACK_URL=https://ads.maxxpixels.com|g' "\$APP_DIR/.env"
    sed -i 's|PORT=.*|PORT=18085|g' "\$APP_DIR/.env"
fi

# Set permissions
chown -R www-data:www-data "\$APP_DIR"
chmod 750 "\$APP_DIR"
chmod 600 "\$APP_DIR/.env"
chmod +x "\$APP_DIR/ad-api" "\$APP_DIR/ad-worker"

# Create systemd service
if [ ! -f "\$SYSTEMD_FILE" ]; then
    cat <<EOF > "\$SYSTEMD_FILE"
[Unit]
Description=Ad Server API Backend Service
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=www-data
WorkingDirectory=\$APP_DIR
ExecStart=\$APP_DIR/ad-api
Restart=always
RestartSec=5
EnvironmentFile=\$APP_DIR/.env

[Install]
WantedBy=multi-user.target
EOF
fi

# Restart backend service
systemctl daemon-reload
systemctl enable adserver
systemctl restart adserver

# Configure Nginx
cp "\$TEMP_DEPLOY/nginx.conf" "\$NGINX_AVAILABLE"
if [ ! -f "\$NGINX_ENABLED" ]; then
    ln -s "\$NGINX_AVAILABLE" "\$NGINX_ENABLED"
fi

# Reload Nginx
nginx -t
systemctl reload nginx

# Cleanup temp files
rm -rf "\$TEMP_DEPLOY"
"@

ssh "$RemoteUser@$RemoteHost" "$RemoteCommand"

echo "=========================================================="
echo " Remote deployment successful! Service is running."
echo "=========================================================="
