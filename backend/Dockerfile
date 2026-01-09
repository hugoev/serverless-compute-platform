# =============================================================================
# SCP Controller - Backend Server
# =============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o scp-server ./cmd/server

# =============================================================================
# Final image
# =============================================================================
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN adduser -D -g '' appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/scp-server /app/scp-server

# Set ownership
RUN chown -R appuser:appuser /app

USER appuser

EXPOSE 50051 8080

ENTRYPOINT ["/app/scp-server"]
