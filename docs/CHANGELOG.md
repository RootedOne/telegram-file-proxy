# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - 2024-04-13

### Added

- Initial release
- Telegram bot with file upload/download functionality
- AWS S3 integration with signed URLs
- User-based access control
- Rate limiting (2 msgs/sec, 120 msgs/min per user)
- Automatic file cleanup and rotation
- Worker pool for concurrent processing
- Structured logging with Zap
- Docker and Docker Compose support
- Comprehensive documentation

### Features

- Download files from URLs or Telegram
- Upload to private S3 bucket
- Generate time-limited download links (12 hours)
- Daily S3 file rotation
- Message retry logic for reliability
- Graceful shutdown
- Environment-based configuration
