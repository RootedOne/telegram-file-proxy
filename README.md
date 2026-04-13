# Telegram File Proxy Bot

Production-ready Telegram bot that downloads files from URLs or Telegram, uploads them to AWS S3, and provides time-limited download links.

## Features

- 🔐 **Access Control**: User ID-based access control
- ⬆️ **Smart Upload**: Download → Upload to S3 → Generate signed URLs
- ⏰ **Automatic Cleanup**: Delete local files after upload, rotate S3 files daily
- 🚀 **Cloud-Native**: Containerized, highly scalable
- 🔄 **Concurrency Safe**: Multi-user support without data overlap
- 📊 **Rate Limiting**: 2 msgs/sec and 120 msgs/min per user
- 🔄 **Message Retry**: Automatic retry for failed messages
- 📝 **Structured Logging**: Production-grade logging with Zap
- 🏗️ **Clean Architecture**: Cloud-native project structure

## Project Structure

```
.
├── cmd/
│   └── bot/
│       ├── main.go          # Entry point
│       ├── handler.go       # Bot logic orchestration
│       └── utils.go         # Helper utilities
├── internal/
│   ├── config/              # Configuration management
│   ├── models/              # Data models
│   ├── telegram/            # Telegram API integration
│   ├── s3/                  # AWS S3 integration
│   ├── ratelimit/           # Rate limiting
│   ├── file/                # File management
│   └── access/              # Access control
├── pkg/
│   └── logger/              # Logging utilities
├── Dockerfile               # Docker image definition
├── docker-compose.yml       # Docker Compose setup
└── .env.example             # Environment variables template
```

## Requirements

- Go 1.21+
- Docker & Docker Compose
- Telegram Bot Token
- AWS S3 credentials (or compatible S3 service)

## Configuration

All configuration is managed via environment variables. Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Key environment variables:

- `TELEGRAM_BOT_TOKEN`: Your Telegram bot token
- `TELEGRAM_API_URL`: Optional custom Telegram API URL (base URL or endpoint format)
- `S3_BUCKET`: S3 bucket name
- `S3_REGION`: AWS region
- `S3_ACCESS_KEY`: AWS access key
- `S3_SECRET_KEY`: AWS secret key
- `ALLOWED_USER_IDS`: Comma-separated Telegram user IDs
- `RATE_LIMIT_PER_SECOND`: Messages per second (default: 2)
- `RATE_LIMIT_PER_MINUTE`: Messages per minute (default: 120)
- `LINK_EXPIRE_TIME`: Signed URL validity (default: 12h)
- `WORKER_COUNT`: Number of concurrent workers (default: 10)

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
go run ./cmd/bot
```

### Run with Docker Compose

```bash
docker-compose up --build
```

### Stop the Bot

```bash
docker-compose down
```

## Usage

1. **Start the bot**: Send `/start` command
2. **Get help**: Send `/help` command
3. **Upload from URL**: Send a file URL (http/https)
4. **Upload from Telegram**: Send a document/file directly
5. **Download**: Click the download link or button (valid for 12 hours)

## Architecture

### Components

**Access Control**: Validates user IDs against allowlist
- Thread-safe user management
- Add/remove users at runtime

**Rate Limiter**: Token bucket algorithm
- Per-user rate limiting
- Separate tracking for second and minute windows

**File Manager**: Handles file lifecycle
- Download, upload, and cleanup
- Daily S3 rotation
- Automatic expired file cleanup

**Telegram Client**: Bot API integration
- Message sending with retry logic
- File downloads from Telegram
- Automatic retry for failed messages

**S3 Client**: AWS S3 integration
- File upload with metadata
- Signed URL generation (time-limited)
- File deletion and cleanup

**Bot Handler**: Main orchestration
- Worker pool for concurrent processing
- Task queue for reliable job processing
- Error handling and logging

## Concurrency Model

- **Worker Pool**: Configurable number of workers (default: 10)
- **Task Queue**: Buffered channel for reliable task distribution
- **Thread-Safe Operations**: All shared data structures use mutexes
- **No Data Overlap**: Each user's files are isolated

## Error Handling

- Automatic retries for failed Telegram messages
- Graceful handling of S3 operations
- Comprehensive logging at all levels
- User-friendly error messages

## Performance Considerations

- **Rate Limiting**: 2 msgs/sec, 120 msgs/min per user
- **File Size**: Configurable max file size (default: 100MB)
- **Worker Pool**: Tune `WORKER_COUNT` based on load
- **Cleanup**: Automatic cleanup runs hourly
- **Rotation**: Daily S3 file rotation

## Security

- ✅ User ID-based access control
- ✅ Signed URLs with expiration time
- ✅ Private S3 bucket with time-limited access
- ✅ Secure credentials via environment variables
- ✅ No sensitive data in logs (by default)

## Troubleshooting

### Bot not responding
- Check `TELEGRAM_BOT_TOKEN` is valid
- Check logs: `docker-compose logs -f telegram-file-proxy`
- Verify user ID is in `ALLOWED_USER_IDS`

### S3 upload fails
- Verify S3 credentials
- Check bucket permissions
- Ensure bucket exists and is accessible
- Verify `S3_BUCKET` and `S3_REGION` are correct

### Rate limit issues
- Check current limits: `RATE_LIMIT_PER_SECOND=2` and `RATE_LIMIT_PER_MINUTE=120`
- Adjust if needed based on requirements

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
# Edit .env with production values
```

3. **Deploy with Docker Compose**
```bash
docker-compose up -d
```

4. **View logs**
```bash
docker-compose logs -f telegram-file-proxy
```

### Kubernetes Deployment

See `k8s/` directory for Kubernetes manifests (ConfigMap, Deployment, Service).

## Documentation

Extended guides are available in the `docs/` directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT License - See LICENSE file for details

## Support

For issues and questions:
- Open an issue on GitHub
- Check existing documentation
- Review logs for error details

## Roadmap

- [ ] Webhook support instead of polling
- [ ] Multiple file batch upload
- [ ] File compression support
- [ ] Database for audit logs
- [ ] Web dashboard for management
- [ ] Metrics and monitoring (Prometheus)
- [ ] Kubernetes manifests
