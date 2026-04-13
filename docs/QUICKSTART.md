# Quick Start Guide

## 🚀 Get Running in 5 Minutes

### Step 1: Prerequisites
- Go 1.21+ OR Docker & Docker Compose
- Telegram Bot Token (from [@BotFather](https://t.me/botfather))
- AWS S3 credentials
- Your Telegram user ID

### Step 2: Clone & Configure
```bash
git clone <repository>
cd telegram-file-proxy

cp .env.example .env
# Edit .env with your values:
# - TELEGRAM_BOT_TOKEN
# - S3_BUCKET, S3_REGION, S3_ACCESS_KEY, S3_SECRET_KEY
# - ALLOWED_USER_IDS (your Telegram user ID)
```

### Step 3: Run

**With Docker (recommended):**
```bash
docker-compose up -d
docker-compose logs -f telegram-file-proxy
```

**With Go:**
```bash
go run ./cmd/bot
```

### Step 4: Test
Send `/start` to your bot on Telegram!

---

## 📦 What's Included

✅ **Complete Telegram Bot**
- User ID-based access control
- Rate limiting (2 msgs/sec, 120 msgs/min)
- Automatic message retry

✅ **File Management**
- Download from URLs or Telegram
- Upload to AWS S3
- Generate 12-hour signed URLs
- Automatic cleanup & rotation

✅ **Production Ready**
- Containerized (Docker)
- Concurrent worker pool
- Structured logging
- Error handling & recovery

✅ **Cloud Native**
- Stateless design
- Environment configuration
- Scalable architecture
- Best practices

---

## 📁 Project Structure

```
.
├── cmd/bot/              # Main application
│   ├── main.go          # Entry point
│   ├── handler.go       # Bot logic
│   └── utils.go         # Helpers
├── internal/            # Core packages
│   ├── config/          # Configuration
│   ├── models/          # Data models
│   ├── telegram/        # Bot client
│   ├── s3/              # S3 integration
│   ├── ratelimit/       # Rate limiting
│   ├── file/            # File management
│   └── access/          # Access control
├── pkg/logger/          # Logging
├── Dockerfile           # Docker image
├── docker-compose.yml   # Development setup
├── README.md            # Full documentation
├── DEPLOYMENT.md        # Deployment guide
├── ARCHITECTURE.md      # Design details
└── API_REFERENCE.md     # API documentation
```

---

## 🔧 Configuration

All via environment variables:

| Variable | Example | Default |
|----------|---------|---------|
| `TELEGRAM_BOT_TOKEN` | `123:ABC...` | - |
| `S3_BUCKET` | `my-bucket` | - |
| `S3_REGION` | `us-east-1` | us-east-1 |
| `S3_ACCESS_KEY` | `AKIA...` | - |
| `S3_SECRET_KEY` | `aws...` | - |
| `ALLOWED_USER_IDS` | `123456,789012` | - |
| `MAX_FILE_SIZE` | `104857600` | 100MB |
| `LINK_EXPIRE_TIME` | `12h` | 12h |
| `WORKER_COUNT` | `10` | 10 |
| `LOG_LEVEL` | `info` | info |

---

## 🎯 Key Features

### Access Control
✅ User ID allowlist
✅ Real-time add/remove
✅ Thread-safe operations

### Rate Limiting
✅ 2 messages/second per user
✅ 120 messages/minute per user
✅ Sliding window algorithm
✅ Per-user tracking

### File Handling
✅ Download from URL or Telegram
✅ S3 upload with metadata
✅ 12-hour signed URLs
✅ Auto-delete local files
✅ Daily S3 rotation

### Reliability
✅ Message retry logic
✅ Graceful shutdown
✅ Error recovery
✅ Concurrent safety

### Operations
✅ Structured logging
✅ Health checks
✅ Metrics tracking
✅ Easy debugging

---

## 🚀 Deploy

### Docker Compose (Single Server)
```bash
docker-compose up -d
```

### AWS ECS
See [DEPLOYMENT.md](DEPLOYMENT.md) for full guide

### Kubernetes
See [DEPLOYMENT.md](DEPLOYMENT.md) for manifests

### Linux Server
```bash
./build.sh
./bot &
```

---

## 📊 Monitoring

```bash
# View logs
docker-compose logs -f

# Check specific errors
docker-compose logs | grep ERROR

# Monitor file size
du -sh downloads/

# S3 bucket info
aws s3 ls s3://bucket --recursive --summarize
```

---

## 🐛 Troubleshooting

### Bot not responding?
1. Check token: `curl "https://api.telegram.org/bot<TOKEN>/getMe"`
2. Check logs: `docker-compose logs`
3. Verify user ID is in `ALLOWED_USER_IDS`

### S3 upload fails?
1. Verify credentials: `aws s3 ls`
2. Check bucket exists: `aws s3api head-bucket --bucket name`
3. Review permissions

### Rate limit too strict?
```env
RATE_LIMIT_PER_SECOND=5
RATE_LIMIT_PER_MINUTE=300
docker-compose restart
```

---

## 📚 Learn More

- [Full README](README.md)
- [Deployment Guide](DEPLOYMENT.md)
- [Architecture](ARCHITECTURE.md)
- [API Reference](API_REFERENCE.md)

---

## 🤝 Contributing

Issues and PRs welcome! Please follow:
1. Go best practices
2. Existing code style
3. Tests for new features
4. Clear commit messages

---

## 📝 License

MIT License - Use freely in your projects

---

## 💡 Tips

- Use `.env.local` for machine-specific settings
- Set `LOG_LEVEL=debug` for troubleshooting
- Monitor worker queue for performance
- Rotate S3 credentials regularly
- Keep bot token secure (never commit)

---

**Ready to get started?** → Run `docker-compose up -d` now! 🎉
