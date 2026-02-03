# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install ca-certificates for go mod download
RUN apk add --no-cache ca-certificates

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary with trimpath for reproducibility
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/api

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Copy config directly from context (runtime artifact)
COPY internal/config/packs.json /app/config/packs.json

# Copy frontend files
COPY web /app/web

# Use nonroot user (provided by distroless)
USER nonroot:nonroot

# Default environment
ENV PORT=8080
ENV CONFIG_PATH=/app/config/packs.json

EXPOSE 8080

ENTRYPOINT ["/app/server"]
