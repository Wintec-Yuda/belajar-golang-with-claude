#!/bin/sh
# Membuat akun contoh dan 25 todo, supaya pagination dan sorting bisa dicoba.
# Jalankan server dulu (make dev p=b2-query/cmd/api), lalu: sh b2-query/seed.sh
B=http://localhost:8080
AKUN='{"email":"demo@contoh.com","password":"rahasia123"}'
curl -s -o /dev/null -X POST $B/v1/auth/register -H 'Content-Type: application/json' -d "$AKUN"
TOKEN=$(curl -s -X POST $B/v1/auth/login -H 'Content-Type: application/json' -d "$AKUN" | sed 's/.*"access_token":"//; s/".*//')
i=1
while [ $i -le 25 ]; do
  case $((i % 3)) in 0) kata="Belajar Go" ;; 1) kata="Belanja" ;; *) kata="Olahraga" ;; esac
  curl -s -o /dev/null -X POST $B/v1/todos -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"judul\":\"$kata $i\"}"
  i=$((i + 1))
done
echo "selesai. Token (berlaku 1 jam):"
echo "TOKEN=$TOKEN"
