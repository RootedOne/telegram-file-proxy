# Deployment Guide

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Telegram Bot Token (from @BotFather)
- AWS S3 credentials or compatible S3 service

### Step 1: Get Your Telegram Bot Token

1. Open Telegram and chat with [@BotFather](https://t.me/botfather)
2. Send `/newbot`
3. Follow the prompts to create a new bot
4. Copy the token provided

### Step 2: Get Your User ID

Send a message to your bot, then use this command:
```bash
curl "https://api.telegram.org/bot<YOUR_TOKEN>/getUpdates"
```
Look for `"id"` in the response under `"from"`.

### Step 3: Clone and Configure

```bash
git clone <repository>
cd telegram-file-proxy

# Copy example environment file
cp .env.example .env

# Edit with your values
nano .env  # or use your preferred editor
```

### Step 4: Update .env

Required variables:
```env
TELEGRAM_BOT_TOKEN=your_bot_token_here
S3_BUCKET=your-bucket-name
S3_REGION=us-east-1
S3_ACCESS_KEY=your_access_key
S3_SECRET_KEY=your_secret_key
ALLOWED_USER_IDS=your_user_id_here
```

### Step 5: Start the Bot

Using Docker Compose (recommended):
```bash
docker-compose up -d
```

Or run locally:
```bash
go run ./cmd/bot
```

### Step 6: Test

Send a message to your bot on Telegram:
- Send `/start` to get started
- Send `/help` for instructions
- Send a file download link or a file document

## Production Deployment

### Deploy on Linux Server

```bash
# 1. SSH into server
ssh user@your-server

# 2. Clone repository
git clone <repository>
cd telegram-file-proxy

# 3. Configure environment
cp .env.example .env
# Edit .env with production values
nano .env

# 4. Make scripts executable
chmod +x build.sh

# 5. Run with Docker Compose
docker-compose up -d

# 6. Check logs
docker-compose logs -f telegram-file-proxy
```

### Using systemd (Without Docker)

Create `/etc/systemd/system/telegram-file-proxy.service`:

```ini
[Unit]
Description=Telegram File Proxy Bot
After=network.target

[Service]
Type=simple
User=telegrambot
WorkingDirectory=/opt/telegram-file-proxy
EnvironmentFile=/opt/telegram-file-proxy/.env
ExecStart=/opt/telegram-file-proxy/bot
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

Then:
```bash
sudo systemctl daemon-reload
sudo systemctl enable telegram-file-proxy
sudo systemctl start telegram-file-proxy
```

### AWS Deployment

#### Option 1: ECS (Recommended)

1. Push Docker image to ECR:
```bash
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin <your-account>.dkr.ecr.us-east-1.amazonaws.com

docker tag telegram-file-proxy:latest <your-account>.dkr.ecr.us-east-1.amazonaws.com/telegram-file-proxy:latest

docker push <your-account>.dkr.ecr.us-east-1.amazonaws.com/telegram-file-proxy:latest
```

2. Create ECS task definition (task-definition.json):
```json
{
  "family": "telegram-file-proxy",
  "containerDefinitions": [
    {
      "name": "telegram-file-proxy",
      "image": "<your-account>.dkr.ecr.us-east-1.amazonaws.com/telegram-file-proxy:latest",
      "memory": 512,
      "cpu": 256,
      "essential": true,
      "environment": [
        {
          "name": "TELEGRAM_BOT_TOKEN",
          "value": "your_token"
        }
      ]
    }
  ]
}
```

3. Register and run:
```bash
aws ecs register-task-definition --cli-input-json file://task-definition.json
aws ecs run-task --cluster your-cluster --task-definition telegram-file-proxy
```

#### Option 2: EC2

1. Launch an EC2 instance with Docker installed
2. Follow Linux server deployment above

### Kubernetes Deployment

Create deployment manifest:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: telegram-file-proxy
spec:
  replicas: 1
  selector:
    matchLabels:
      app: telegram-file-proxy
  template:
    metadata:
      labels:
        app: telegram-file-proxy
    spec:
      containers:
      - name: telegram-file-proxy
        image: telegram-file-proxy:latest
        env:
        - name: TELEGRAM_BOT_TOKEN
          valueFrom:
            secretKeyRef:
              name: telegram-secrets
              key: token
        - name: S3_BUCKET
          valueFrom:
            configMapKeyRef:
              name: telegram-config
              key: s3_bucket
        volumeMounts:
        - name: downloads
          mountPath: /app/downloads
      volumes:
      - name: downloads
        emptyDir: {}
```

Deploy:
```bash
kubectl apply -f deployment.yaml
```

## Monitoring

### Check Bot Status

```bash
# View logs
docker-compose logs -f telegram-file-proxy

# View specific error
docker-compose logs telegram-file-proxy | grep ERROR
```

### Monitor File Size

```bash
# Check download directory size
du -sh downloads/

# Check S3 bucket size (AWS CLI)
aws s3 ls s3://your-bucket --recursive --summarize --human-readable
```

### Restart Bot

```bash
docker-compose restart telegram-file-proxy
```

## Troubleshooting

### Bot not responding

**Check token:**
```bash
curl "https://api.telegram.org/bot<YOUR_TOKEN>/getMe"
```

**Check logs:**
```bash
docker-compose logs telegram-file-proxy | tail -50
```

### S3 upload fails

**Verify credentials:**
```bash
aws s3 ls --profile default
```

**Check bucket permissions:**
```bash
aws s3api head-bucket --bucket your-bucket
```

### Rate limiting too strict

Adjust in `.env`:
```env
RATE_LIMIT_PER_SECOND=5
RATE_LIMIT_PER_MINUTE=200
```

Then restart:
```bash
docker-compose restart telegram-file-proxy
```

## Maintenance

### Backup Important Data

```bash
# Backup configuration
cp .env .env.backup

# Check S3 bucket content
aws s3 ls s3://your-bucket --recursive
```

### Update Bot

```bash
# Pull latest code
git pull

# Rebuild and restart
docker-compose up -d --build
```

### Scale for High Load

Increase worker count in `.env`:
```env
WORKER_COUNT=20
```

Then restart:
```bash
docker-compose restart telegram-file-proxy
```

## Security Checklist

- [ ] Use strong S3 credentials
- [ ] Restrict S3 bucket permissions
- [ ] Enable S3 encryption
- [ ] Rotate S3 credentials regularly
- [ ] Use HTTPS for all connections
- [ ] Keep bot token secret
- [ ] Enable logging and monitoring
- [ ] Set up firewall rules
- [ ] Regular backups

## Performance Tuning

### Optimize for Throughput

```env
WORKER_COUNT=20
RATE_LIMIT_PER_SECOND=5
RATE_LIMIT_PER_MINUTE=300
MAX_FILE_SIZE=500000000  # 500MB
```

### Optimize for Reliability

```env
WORKER_COUNT=5
RATE_LIMIT_PER_SECOND=2
RATE_LIMIT_PER_MINUTE=120
```

### Optimize for Cost

```env
LINK_EXPIRE_TIME=1h  # Shorter expiry = less S3 requests
ROTATION_CLEANUP_TIME=12h  # More frequent cleanup
```

## Support

For issues, check:
1. Bot logs: `docker-compose logs telegram-file-proxy`
2. GitHub issues
3. Telegram bot documentation

## Additional Resources

- [Telegram Bot API](https://core.telegram.org/bots/api)
- [AWS S3 Documentation](https://docs.aws.amazon.com/s3/)
- [Docker Compose Guide](https://docs.docker.com/compose/)
