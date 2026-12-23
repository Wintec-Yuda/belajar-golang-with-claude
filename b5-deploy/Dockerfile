# Build dari ROOT repo:  docker build -f b5-deploy/Dockerfile -t b5-api .

# Tahap 1: kompilasi.
FROM golang:1.26 AS build
WORKDIR /src
# BARU: dependensi disalin lebih dulu, sehingga layer ini dipakai ulang (cache)
# selama go.mod/go.sum tidak berubah.
COPY go.mod go.sum ./
RUN go mod download
COPY b5-deploy ./b5-deploy
# BARU: versi ditanam ke binary saat build (-X), supaya tahu apa yang sedang jalan.
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/api ./b5-deploy/cmd/api

# Tahap 2: hanya binary. Tanpa shell, tanpa compiler, bukan root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
# BARU: image tidak punya curl/shell, jadi binary memeriksa dirinya sendiri.
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 CMD ["/api", "healthcheck"]
ENTRYPOINT ["/api"]
