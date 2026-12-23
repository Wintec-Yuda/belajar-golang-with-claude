#!/bin/sh
# Membuat b5-deploy/.env berisi rahasia acak. Tidak menimpa yang sudah ada.
set -e
cd "$(dirname "$0")"
[ -f .env ] && { echo ".env sudah ada, tidak diubah"; exit 0; }
umask 077
cat > .env <<ISI
DB_PASSWORD=$(openssl rand -hex 24)
JWT_SECRET=$(openssl rand -hex 32)
DOMAIN=localhost
ISI
echo "b5-deploy/.env dibuat"
