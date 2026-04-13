## API Reference

### Telegram Commands

The bot supports the following Telegram commands:

#### `/start`
Starts the bot and shows welcome message.

**Response:**
```
👋 Welcome! Send me a file download link and I'll upload it to our secure storage.
```

#### `/help`
Shows usage instructions.

**Response:**
```
📖 How to use this bot:

1. Send me a file download link
2. I'll download and upload it to secure storage
3. You'll get a download link valid for 12 hours

Supported: Files up to 100MB
```

### Message Types Supported

#### Text Messages
- File download URLs (http/https)
- Commands (/start, /help)

**Example:**
```
User: https://example.com/largefile.zip
Bot: ⏳ Processing your file, please wait...
Bot: ✅ File uploaded successfully!
     📥 Download File
     ⏰ Link expires in 12 hours
     📦 File size: 45.32 MB
```

#### Document/File Messages
Users can directly send files to the bot.

**Example:**
```
User: [sends document]
Bot: ⏳ Processing your file, please wait...
Bot: ✅ File uploaded successfully!
```

### Response Messages

#### Success Response
```
✅ File uploaded successfully!

📥 Download File

⏰ Link expires in 12 hours
📦 File size: X.XX MB
```

#### Error Responses

**File too large:**
```
❌ File size exceeds maximum allowed: XXX MB > 100 MB
```

**Download failed:**
```
❌ Failed to download file: [error details]
```

**Upload failed:**
```
❌ Failed to upload file: [error details]
```

**Rate limit:**
```
⚠️ You've exceeded the rate limit. Please wait before sending more requests.
```

**Unauthorized:**
```
❌ You are not authorized to use this bot.
```

### Configuration Parameters

#### Environment Variables

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `TELEGRAM_BOT_TOKEN` | string | - | Telegram bot token (required) |
| `S3_BUCKET` | string | - | S3 bucket name (required) |
| `S3_REGION` | string | us-east-1 | AWS region |
| `S3_ACCESS_KEY` | string | - | AWS access key |
| `S3_SECRET_KEY` | string | - | AWS secret key |
| `S3_ENDPOINT` | string | - | Custom S3 endpoint (optional) |
| `ALLOWED_USER_IDS` | string | - | Comma-separated user IDs (required) |
| `DOWNLOAD_DIR` | string | /tmp/telegram-downloads | Local download directory |
| `MAX_FILE_SIZE` | int | 104857600 | Max file size in bytes (100MB) |
| `LINK_EXPIRE_TIME` | duration | 12h | Signed URL expiry time |
| `ROTATION_CLEANUP_TIME` | duration | 24h | Daily cleanup interval |
| `RATE_LIMIT_PER_SECOND` | int | 2 | Messages per second per user |
| `RATE_LIMIT_PER_MINUTE` | int | 120 | Messages per minute per user |
| `WORKER_COUNT` | int | 10 | Concurrent workers |
| `LOG_LEVEL` | string | info | Log level (debug, info, warn, error) |

#### Duration Format
Use Go duration format:
- `1s` - 1 second
- `1m` - 1 minute
- `1h` - 1 hour
- `24h` - 24 hours

#### Byte Size Format
Use bytes:
- `1048576` - 1 MB
- `104857600` - 100 MB
- `1073741824` - 1 GB

### Rate Limiting Details

#### Per-User Limits
- **Per Second**: 2 messages (default)
- **Per Minute**: 120 messages (default)

#### Calculation
- Sliding window algorithm
- Separate tracking for each user
- Automatic cleanup of old timestamps

#### Example Scenarios

**Scenario 1: Fast requests**
```
Second 0: User sends message 1 ✅
Second 0: User sends message 2 ✅
Second 0: User sends message 3 ❌ (exceeds 2/sec limit)
Second 1: User sends message 3 ✅ (window reset)
```

**Scenario 2: Sustained requests**
```
Minute 0: User sends 120 messages ✅
Minute 0: User sends message 121 ❌ (exceeds 120/min limit)
Minute 1: User sends message 121 ✅ (window reset)
```

### File Lifecycle

1. **Receive** (0s): User sends file link or document
2. **Download** (5-60s): Bot downloads from source
3. **Validate** (0.1s): Check file size
4. **Upload** (10-300s): Upload to S3
5. **Generate URL** (0.5s): Create signed URL
6. **Send** (1s): Send Telegram message
7. **Cleanup** (0.1s): Delete local file
8. **Expire** (12h): Signed URL expires
9. **Rotate** (24h): Auto-delete from S3

### Error Codes

Not explicitly numbered, but errors include:

| Error | Cause | Solution |
|-------|-------|----------|
| "file too large" | File exceeds max size | Reduce file size |
| "download failed" | Can't fetch source | Check URL is valid |
| "upload failed" | S3 error | Check AWS credentials |
| "rate limit exceeded" | Too many requests | Wait before retrying |
| "unauthorized" | User not in allowlist | Contact admin |

### Metrics and Monitoring

The bot collects (internally):
- Processed file count
- Failed file count
- Successful file count
- Active workers
- Per-user rate limit usage

**Access via logs:**
```bash
docker-compose logs telegram-file-proxy | grep INFO
```

