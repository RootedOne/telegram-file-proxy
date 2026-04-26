# S3 File Proxy API

Production-ready REST API that receives file uploads and stores them directly in AWS S3, providing 30-minute time-limited download links and automatically deleting the files from S3 upon expiration.

## Features

- 🔐 **Access Control**: API Key-based access control
- ⬆️ **Smart Upload**: Direct file upload to S3 → Generate signed URLs
- ⏰ **Automatic Cleanup**: Delete local files after upload, physically delete files from S3 exactly 30 minutes after upload
- 🚀 **Cloud-Native**: Containerized, highly scalable
- 📝 **Structured Logging**: Production-grade logging with Zap
- 🏗️ **Clean Architecture**: Cloud-native project structure

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go          # Entry point
├── internal/
│   ├── api/                 # HTTP server and routing
│   ├── config/              # Configuration management
│   ├── models/              # Data models
│   ├── s3/                  # AWS S3 integration
│   └── file/                # File management and cleanup tasks
├── pkg/
│   └── logger/              # Logging utilities
├── Dockerfile               # Docker image definition
├── docker-compose.yml       # Docker Compose setup
└── .env.example             # Environment variables template
```

## Requirements

- Go 1.21+
- Docker & Docker Compose
- AWS S3 credentials (or compatible S3 service)

## Configuration

All configuration is managed via environment variables. Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Key environment variables:

- `API_KEY`: A secure string used to authenticate API requests.
- `PORT`: HTTP Server port (default: 8080)
- `S3_BUCKET`: S3 bucket name
- `S3_REGION`: AWS region
- `S3_ACCESS_KEY`: AWS access key
- `S3_SECRET_KEY`: AWS secret key
- `S3_ENDPOINT`: Optional S3 custom endpoint (e.g., for MinIO)
- `MAX_FILE_SIZE`: Maximum allowed file upload size (default: 104857600 bytes)

## Local Development

### Prerequisites

```bash
# Install Go dependencies
go mod download

# Setup environment
cp .env.example .env
# Edit .env with your values
```

### Run Locally

```bash
go run ./cmd/api
```

### Run with Docker Compose

```bash
docker-compose up --build
```

### Stop the Server

```bash
docker-compose down
```

## Usage

You can upload files to the API using `curl` or any HTTP client. Ensure you include your API key in the `X-API-Key` header.

**Upload a File:**

```bash
curl -X POST http://localhost:8080/upload \
  -H "X-API-Key: your_secure_api_key_here" \
  -F "file=@/path/to/your/file.pdf"
```

**Response Example:**

```json
{
  "success": true,
  "file_id": "ab12cd34...",
  "filename": "file.pdf",
  "size": 1048576,
  "signed_url": "https://your-bucket.s3.amazonaws.com/...",
  "expires_at": "2023-10-25T15:30:00Z"
}
```

The returned `signed_url` is valid for 30 minutes, after which the file is automatically and permanently deleted from S3.

## Architecture

### Components

**API Server**: Handles incoming HTTP multipart requests, performs authentication, and streams uploads to S3.
**File Manager**: Handles file lifecycle (local save, S3 upload, local cleanup, and a background task polling every minute to physically delete files that reach their 30-minute expiration).
**S3 Client**: AWS S3 integration, enabling multipart upload, signed URL generation, and permanent deletion.

## Security

- ✅ Strict API key validation via `X-API-Key` header.
- ✅ Signed URLs with 30-minute expiration time.
- ✅ Absolute physical deletion of files from S3 directly after the 30-minute window closes.
- ✅ Secure credentials via environment variables.

## Troubleshooting

### API Returns Unauthorized
- Ensure you are passing the correct `X-API-Key` header matching the `API_KEY` defined in `.env`.

### S3 Upload Fails
- Verify S3 credentials.
- Check bucket permissions.
- Ensure the bucket exists and is accessible.
- Verify `S3_BUCKET` and `S3_REGION` are correct.

## Logging

Default log level: `info`

Available levels: `debug`, `info`, `warn`, `error`

Change via `LOG_LEVEL` environment variable:

```bash
LOG_LEVEL=debug docker-compose up
```

## Deployment

### Production Deployment

1. **Clone repository**
```bash
git clone <repository>
cd telegram-file-proxy
```

2. **Configure environment**
```bash
cp .env.example .env
# Edit .env with production values (ensure you generate a strong API_KEY)
```

3. **Deploy with Docker Compose**
```bash
docker-compose up -d
```

4. **View logs**
```bash
docker-compose logs -f s3-file-proxy
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT License - See LICENSE file for details
