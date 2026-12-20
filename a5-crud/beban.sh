#!/bin/sh
# Menembak POST /todos 200 kali, 20 sekaligus, untuk memancing data race.
# Jalankan server dengan: make serve-race p=a5-crud   (terminal lain)
seq 200 | xargs -P 20 -I{} curl -s -o /dev/null -X POST localhost:8080/todos -d '{"judul":"beban {}"}'
echo "selesai. total todo:"
curl -s localhost:8080/todos | grep -o '"id"' | wc -l
