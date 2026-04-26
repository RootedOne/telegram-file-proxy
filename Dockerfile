FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/api

# Runtime stage
FROM alpine:3.18

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/api-server .

# Create download directory
RUN mkdir -p /app/downloads

# Set environment variables
ENV LOG_LEVEL=info
ENV DOWNLOAD_DIR=/app/downloads
ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["./api-server"]
