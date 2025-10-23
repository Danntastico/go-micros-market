# Learning: Multi-stage Docker build for smaller images
# Stage 1: Build the application
FROM golang:1.22-alpine AS builder

# Learning: Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Learning: Copy go.mod and go.sum first for better caching
# Docker caches layers, so dependencies are only re-downloaded when these files change
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY . .

# Learning: Build the application
# CGO_ENABLED=0 creates a static binary
# -ldflags="-w -s" strips debug information for smaller binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /app/user-service \
    ./cmd/api/main.go

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Learning: Run as non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

# Learning: Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Learning: Copy only the compiled binary from builder stage
COPY --from=builder /app/user-service .

# Copy migrations (optional, if running migrations from app)
COPY --from=builder /app/migrations ./migrations

# Change ownership to non-root user
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8081

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8081/health || exit 1

# Run the application
ENTRYPOINT ["/app/user-service"]

