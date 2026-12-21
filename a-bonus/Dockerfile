# Build dari ROOT repo:  docker build -f a-bonus/Dockerfile -t bonus-api .

# Tahap 1: kompilasi. Pakai versi Go yang masih mendapat perbaikan keamanan.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY a-bonus ./a-bonus
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./a-bonus/cmd/api

# Tahap 2: hanya binary. Tanpa shell, tanpa compiler, bukan root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
