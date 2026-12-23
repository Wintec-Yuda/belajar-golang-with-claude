# Build dari ROOT repo:  docker build -f b2-query/Dockerfile -t b2-api .

# Tahap 1: kompilasi. Pakai versi Go yang masih mendapat perbaikan keamanan.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY b2-query ./b2-query
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./b2-query/cmd/api

# Tahap 2: hanya binary. Tanpa shell, tanpa compiler, bukan root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
