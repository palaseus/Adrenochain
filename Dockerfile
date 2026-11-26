# Multi-stage Docker build for adrenochain
FROM golang:1.26.11-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make gcc musl-dev

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the native build inputs independently of experiment scripts.
COPY cmd/ ./cmd/
COPY pkg/ ./pkg/

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -buildvcs=false -o adrenochain ./cmd/gochain

# Production stage
FROM alpine:latest

# Install runtime dependencies. wget is the process the image health check runs.
RUN apk --no-cache add ca-certificates tzdata wget

# Create non-root user
RUN adduser -D -s /bin/sh adrenochain

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/adrenochain .

# Copy configuration files
COPY config/ ./config/
COPY scripts/ ./scripts/

# Create data directory
RUN mkdir -p /app/data && chown -R adrenochain:adrenochain /app

# Switch to non-root user
USER adrenochain

# Expose ports
EXPOSE 8080 8081 9090 30303

# Health check. The monitoring server binds loopback port 8081 inside the container.
HEALTHCHECK --interval=30s --timeout=10s --start-period=20s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:8081/health || exit 1

# Supported private-testnet command. It does not read config/production.yaml.
# That file is not the native node profile. Ports stay on container loopback
# unless the operator overrides --listen-ip. Do not publish them by default.
CMD ["./adrenochain", "--data-dir", "/app/data", "--listen-ip", "127.0.0.1", "--no-discovery", "--network", "devnet"]
