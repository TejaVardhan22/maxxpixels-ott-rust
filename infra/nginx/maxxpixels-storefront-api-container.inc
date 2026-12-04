# Include in the storefront server block when Nginx shares the OTT Docker bridge.
# Keep the existing routing for Games and playback media, and place this before broader regex locations.
location ~ ^/api/v1/(?!games(?:/|$)|playback/media(?:/|$)) {
    resolver 127.0.0.11 valid=10s ipv6=off;
    set $maxx_storefront_api http://maxx-monolith:8081;
    proxy_pass $maxx_storefront_api;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 300s;
}
