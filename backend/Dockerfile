
# Stage 1: Build the Go application
FROM golang:1.26.0-alpine AS builder

WORKDIR /app

# Install certificates and git for dependency downloads
RUN apk add --no-cache ca-certificates git

# Copy dependency definitions first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY . .

# Build a static Linux executable
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /app/much-to-do ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.22

WORKDIR /app

# Update Alpine packages and install certificates
RUN apk update \
    && apk upgrade --no-cache \
    && apk add --no-cache ca-certificates \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

# Copy only the compiled application
COPY --from=builder --chown=appuser:appgroup \
    /app/much-to-do /app/much-to-do

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/much-to-do"]
