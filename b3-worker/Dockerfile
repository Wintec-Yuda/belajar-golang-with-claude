# Build dari ROOT repo:  docker build -f b3-worker/Dockerfile -t b3-api .

# Tahap 1: kompilasi. Pakai versi Go yang masih mendapat perbaikan keamanan.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY b3-worker ./b3-worker
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./b3-worker/cmd/api

# Tahap 2: hanya binary. Tanpa shell, tanpa compiler, bukan root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
