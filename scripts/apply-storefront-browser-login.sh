#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
nginx_container=maxxpixels-nginx
nginx_root=/opt/maxxpixels-nginx
vhost=$nginx_root/conf.d/maxxpixels.conf
snippet=$nginx_root/conf.d/maxxpixels-storefront-api.inc
include_line='include /etc/nginx/conf.d/maxxpixels-storefront-api.inc;'

test -f "$vhost"
docker exec "$nginx_container" nginx -t
if ! docker exec "$nginx_container" wget -T 5 -qO /dev/null http://maxx-monolith:8081/health; then
    echo 'Nginx could not reach maxx-monolith:8081. Check the shared Docker network and API health.' >&2
    exit 1
fi

backup_dir=$(mktemp -d "$nginx_root/.browser-login-backup.XXXXXX")
cp -p "$vhost" "$backup_dir/vhost.original"
if [[ -e "$snippet" ]]; then
    cp -p "$snippet" "$backup_dir/snippet.original"
fi

cp -p "$vhost" "$backup_dir/vhost.new"
if ! awk -v include_line="$include_line" '
    /^[[:space:]]*server[[:space:]]*\{/ { storefront = 0 }
    /^[[:space:]]*server_name[[:space:]]+maxxpixels[.]com[[:space:]]+www[.]maxxpixels[.]com[[:space:]]*;[[:space:]]*$/ {
        storefront = 1
        matches++
        print
        print "    " include_line
        next
    }
    storefront && /^[[:space:]]*include[[:space:]]+\/etc\/nginx\/conf[.]d\/maxxpixels-storefront-api[.]inc[[:space:]]*;/ { next }
    storefront && /^[[:space:]]*location[[:space:]]/ && $0 ~ /[\/(|]api([\/|()]|[[:space:]])/ { custom_api_route = 1 }
    { print }
    END { if (matches != 1 || custom_api_route) exit 1 }
' "$vhost" > "$backup_dir/vhost.new"; then
    echo 'Expected one storefront server with no custom API location. The active configuration was left intact.' >&2
    exit 1
fi

install -m 0644 "$repo_root/infra/nginx/maxxpixels-storefront-api-container.inc" "$backup_dir/snippet.new"
restore_config() {
    cp -p "$backup_dir/vhost.original" "$vhost"
    if [[ -f "$backup_dir/snippet.original" ]]; then
        cp -p "$backup_dir/snippet.original" "$snippet"
    else
        rm -f "$snippet"
    fi
    echo "Restored the original Nginx configuration from $backup_dir." >&2
}

trap restore_config EXIT
mv -f "$backup_dir/snippet.new" "$snippet"
mv -f "$backup_dir/vhost.new" "$vhost"
docker exec "$nginx_container" nginx -t
docker exec "$nginx_container" nginx -s reload
trap - EXIT

echo "Storefront API routing updated. Original configuration saved in $backup_dir."
