# Architecture & Design

## System Overview

The Telegram File Proxy Bot is a microservice-based application designed with cloud-native principles for:
- High concurrency
- Reliability
- Scalability
- Clean separation of concerns

## Component Architecture

```
┌─────────────────────────────────────────────┐
│           Telegram Users                    │
└────────────────┬────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────┐
│        Telegram Bot API                     │
├─────────────────────────────────────────────┤
│  - Receives messages                        │
│  - Sends replies                            │
│  - Downloads files                          │
└────────────────┬────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────┐
│      BotHandler (Main Orchestrator)         │
├─────────────────────────────────────────────┤
│  - Routes updates                           │
│  - Validates users                          │
│  - Enforces rate limits                     │
│  - Manages task queue                       │
└────┬─────────────┬─────────────────────────┬─┘
     │             │                         │
     ▼             ▼                         ▼
┌──────────┐  ┌──────────┐          ┌──────────┐
│AccessCtrl│  │RateLimter│          │Worker Pool│
├──────────┤  ├──────────┤          ├──────────┤
│Validates │  │Enforces  │          │Processes │
│user IDs  │  │limits    │          │tasks     │
└──────────┘  └──────────┘          └────┬─────┘
                                          │
            ┌─────────────────────────────┼─────────────────────────────┐
            │                             │                             │
            ▼                             ▼                             ▼
      ┌──────────────┐            ┌──────────────┐            ┌──────────────┐
      │TelegramClient│            │FileManager   │            │S3Client      │
      ├──────────────┤            ├──────────────┤            ├──────────────┤
      │- SendMessage │            │- Download    │            │- Upload      │
      │- Retry logic │            │- Upload      │            │- Signed URLs │
      │- Download    │            │- Cleanup     │            │- Delete      │
      │- GetUpdates  │            │- Rotate      │            │- Verify      │
      └──────────────┘            └──────────────┘            └──────────────┘
            │                             │                             │
            └─────────────────────────────┴─────────────────────────────┘
                                          │
                    ┌─────────────────────┴─────────────────────┐
                    │                                           │
                    ▼                                           ▼
            ┌──────────────────┐                        ┌──────────────────┐
            │Local Filesystem  │                        │AWS S3            │
            ├──────────────────┤                        ├──────────────────┤
            │Temp downloads    │                        │Private bucket    │
            │Auto-deleted      │                        │Time-limited URLs │
            └──────────────────┘                        └──────────────────┘
```

## Data Flow

### File Upload Flow

```
1. User sends file link
   ↓
2. Telegram sends update to bot
   ↓
3. BotHandler validates user & rate limit
   ↓
4. Task enqueued to queue
   ↓
5. Worker picks up task
   ↓
6. Download file from source (Telegram or URL)
   ↓
7. Validate file size
   ↓
8. Upload to S3
   ↓
9. Generate signed URL (12-hour expiry)
   ↓
10. Send Telegram message with download link
    ↓
11. Delete local file
    ↓
12. Update status in tracking
```

### Message Flow with Retry

```
1. Send message to Telegram
   ├─ Success → Mark as "sent"
   └─ Failure → Mark as "failed"
   
2. Every 30 seconds, retry failed messages
   ├─ Success → Mark as "sent"
   ├─ Max retries reached → Mark as "failed"
   └─ Retry count < max → Keep in retry queue
```

## Concurrency Model

### Worker Pool Pattern

```
Main goroutine
    ↓
Listen for updates ──┐
                    ├─→ Task Queue (buffered channel)
Validate & enqueue ─┘
                    ↓
        ┌───────────────────────────┐
        │  Worker Pool (N workers)  │
        ├───────────────────────────┤
        │ Worker 1  │ Worker 2  │...│
        │ Process   │ Process   │...│
        │ Task A    │ Task B    │...│
        └───────────────────────────┘
                    ↓
            Concurrent execution
```

### Thread Safety

All shared data structures use mutexes:

```go
// RWMutex for read-heavy operations
mu sync.RWMutex

// Lock for writes
mu.Lock()
defer mu.Unlock()

// RLock for reads
mu.RLock()
defer mu.RUnlock()
```

## Rate Limiting Strategy

Token bucket algorithm per user:

```
┌─────────────────────────────────────────┐
│ Per-second limit: 2 messages            │
│ Per-minute limit: 120 messages          │
├─────────────────────────────────────────┤
│ User A │ [Timestamp1, Timestamp2]       │
│ User B │ [Timestamp1]                   │
│ User C │ []                             │
├─────────────────────────────────────────┤
│ On new message:                         │
│ 1. Clean old timestamps (> window old) │
│ 2. Check count < limit                 │
│ 3. Add new timestamp                   │
└─────────────────────────────────────────┘
```

## File Lifecycle

```
Phase 1: Download
├─ Create file entry
├─ Download from source
├─ Verify size
└─ Status: "downloading"

Phase 2: Upload
├─ Upload to S3
├─ Generate signed URL
├─ Add metadata
└─ Status: "uploaded"

Phase 3: Cleanup
├─ Delete local file
├─ Track expiration (12h + buffer)
└─ Mark for eventual deletion (72h)

Phase 4: Rotation
├─ Daily cleanup job
├─ Delete expired S3 files
├─ Clean local download directory
└─ Archive if needed
```

## Configuration Management

```
Environment Variables
    ↓
Config struct (internal/config/config.go)
    ├─ TelegramToken
    ├─ S3Bucket
    ├─ AllowedUserIDs
    ├─ RateLimitPerSecond
    ├─ RateLimitPerMinute
    └─ ...other settings
    ↓
Passed to components
    ├─ TelegramClient
    ├─ S3Client
    ├─ FileManager
    ├─ AccessController
    └─ RateLimiter
```

## Error Handling Strategy

### Levels of Error Handling

```
Level 1: Immediate (User-facing)
└─ Send error message to user
└─ Log error with context
└─ Mark task as failed

Level 2: Retry (Transparent)
└─ Automatic retry with exponential backoff
└─ Max retries limit
└─ Log each attempt

Level 3: Graceful Degradation
└─ Continue operation if non-critical
└─ Fall back to alternatives
└─ Alert if multiple failures

Level 4: Shutdown
└─ Graceful shutdown on critical errors
└─ Wait for in-flight requests
└─ Clean up resources
```

## Logging Strategy

```
Debug Level
├─ Worker started/stopped
├─ Task processing details
└─ Rate limit checks

Info Level
├─ Bot initialized
├─ File uploaded successfully
├─ Message sent
└─ Lifecycle events

Warn Level
├─ Rate limit exceeded
├─ Retry attempts
├─ File cleanup failures
└─ Non-critical errors

Error Level
├─ Failed uploads
├─ Configuration errors
├─ Unauthorized access
└─ Critical failures
```

## Performance Characteristics

### Time Complexity

| Operation | Complexity | Notes |
|-----------|-----------|-------|
| Check access | O(1) | Hash map lookup |
| Check rate limit | O(n) | n = requests in window |
| Add file to track | O(1) | Hash map insert |
| Find file | O(1) | Hash map lookup |
| List user files | O(m) | m = user's total files |

### Space Complexity

| Component | Complexity | Notes |
|-----------|-----------|-------|
| Access control | O(u) | u = number of allowed users |
| Rate limiter | O(u×w) | w = window size ~120 |
| File tracking | O(f) | f = active files |
| Confirmation queue | O(m) | m = in-flight messages |

### Throughput

With default settings:
- **Max messages/sec**: 2 per user
- **Max messages/min**: 120 per user
- **Workers**: 10 concurrent
- **Queue size**: 100 tasks buffered
- **Estimated throughput**: 20 concurrent file operations

## Scalability

### Vertical Scaling (More Resources)

```env
WORKER_COUNT=50        # More workers
RATE_LIMIT_PER_SECOND=10
RATE_LIMIT_PER_MINUTE=500
```

### Horizontal Scaling

For multiple instances:
1. Use Redis for shared rate limiting
2. Use shared database for access control
3. Use RabbitMQ or SQS for task queue
4. Use shared S3 bucket (already supported)

## Deployment Options

### Single Instance
- Simplest setup
- Good for < 100 concurrent users
- Single point of failure

### Docker Compose (Multi-container)
- Prod-ready on single server
- Easy to manage dependencies
- Scaling within host

### Kubernetes
- Auto-scaling
- High availability
- Production grade
- Complex setup

## Security Architecture

```
User Authentication
├─ Telegram user ID validation
├─ Allowlist checking
└─ Per-user isolation

Data Protection
├─ Private S3 bucket
├─ Time-limited signed URLs
├─ Automatic cleanup
└─ No sensitive data in logs

Transport Security
├─ Telegram API (HTTPS)
├─ AWS S3 (HTTPS)
└─ Environment variables for secrets

Access Control
├─ User-based
├─ Rate limiting
├─ Task validation
└─ Error boundaries
```

## Future Enhancements

### Short Term
- [ ] Webhook support (no polling)
- [ ] Request logging/audit trail
- [ ] Better error messages

### Medium Term
- [ ] Redis for distributed rate limiting
- [ ] Database for persistent tracking
- [ ] Metrics/monitoring (Prometheus)
- [ ] Admin dashboard

### Long Term
- [ ] Multi-region S3 support
- [ ] Cloud storage integration (Google Drive, OneDrive)
- [ ] File compression
- [ ] Batch operations
- [ ] Payment integration

