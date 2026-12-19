FROM golang:1.24

# air = hot reload untuk server (restart otomatis saat kode disimpan).
# Versi dipatok: air terbaru butuh Go >= 1.26, sedangkan image ini Go 1.24.
RUN go install github.com/air-verse/air@v1.61.7

WORKDIR /app
