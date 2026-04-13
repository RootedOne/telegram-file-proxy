package telegram

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"telegram-file-proxy/internal/models"
	"telegram-file-proxy/pkg/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

// Client wraps Telegram bot API
type Client struct {
	bot               *tgbotapi.BotAPI
	updates           tgbotapi.UpdatesChannel
	confirmationMap   map[int]*models.ConfirmationStatus
	confirmationMutex sync.RWMutex
	retryTicker       *time.Ticker
	done              chan struct{}
}

// New creates a new Telegram client
func New(token string, apiURL string) (*Client, error) {
	endpoint := tgbotapi.APIEndpoint
	if apiURL != "" {
		if strings.Contains(apiURL, "%s") {
			endpoint = apiURL
		} else {
			endpoint = strings.TrimRight(apiURL, "/") + "/bot%s/%s"
		}
	}

	bot, err := tgbotapi.NewBotAPIWithAPIEndpoint(token, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	bot.Debug = false

	// Verify token
	me, err := bot.GetMe()
	if err != nil {
		return nil, fmt.Errorf("failed to get bot info: %w", err)
	}

	logger.Info("Telegram bot initialized",
		zap.String("username", me.UserName),
		zap.Int64("id", me.ID),
		zap.String("api_endpoint", endpoint),
	)

	client := &Client{
		bot:             bot,
		confirmationMap: make(map[int]*models.ConfirmationStatus),
		retryTicker:     time.NewTicker(30 * time.Second), // retry every 30 seconds
		done:            make(chan struct{}),
	}

	// Start listening for updates
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)
	client.updates = updates

	// Start retry worker
	go client.retryFailedMessages()

	return client, nil
}

// GetUpdates returns the updates channel
func (c *Client) GetUpdates() tgbotapi.UpdatesChannel {
	return c.updates
}

// SendMessage sends a message to a user with retry logic
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) (*models.ConfirmationStatus, error) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeMarkdown

	status := &models.ConfirmationStatus{
		UserID:     chatID,
		Status:     "pending",
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Try sending immediately
	sentMsg, err := c.bot.Send(msg)
	if err != nil {
		logger.Warn("Failed to send message (will retry)",
			zap.Int64("chat_id", chatID),
			zap.String("text", text),
			zap.Error(err),
		)
		status.SetStatus("failed")
		status.IncrementRetry()
	} else {
		status.MessageID = sentMsg.MessageID
		status.SetStatus("sent")
		logger.Info("Message sent successfully",
			zap.Int64("chat_id", chatID),
			zap.Int("message_id", sentMsg.MessageID),
		)

		c.confirmationMutex.Lock()
		c.confirmationMap[sentMsg.MessageID] = status
		c.confirmationMutex.Unlock()
	}

	// Add to confirmation tracking for retries
	if status.GetStatus() == "failed" {
		c.confirmationMutex.Lock()
		// Use a temporary ID for failed messages (store in map with derived key)
		tempID := int((-status.UserID) % 10000)
		c.confirmationMap[tempID] = status
		c.confirmationMutex.Unlock()
	}

	return status, nil
}

// SendMessageWithFile sends a message with a file to a user
func (c *Client) SendMessageWithFile(ctx context.Context, chatID int64, text string, fileURL string) (*models.ConfirmationStatus, error) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeMarkdown

	// Add inline button with file link
	inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("📥 Download File", fileURL),
		),
	)
	msg.ReplyMarkup = inlineKeyboard

	status := &models.ConfirmationStatus{
		UserID:     chatID,
		Status:     "pending",
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Try sending immediately
	sentMsg, err := c.bot.Send(msg)
	if err != nil {
		logger.Warn("Failed to send message with file (will retry)",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
		status.SetStatus("failed")
		status.IncrementRetry()
	} else {
		status.MessageID = sentMsg.MessageID
		status.SetStatus("sent")
		logger.Info("Message with file sent successfully",
			zap.Int64("chat_id", chatID),
			zap.Int("message_id", sentMsg.MessageID),
		)

		c.confirmationMutex.Lock()
		c.confirmationMap[sentMsg.MessageID] = status
		c.confirmationMutex.Unlock()
	}

	// Add to tracking for retries
	if status.GetStatus() == "failed" {
		c.confirmationMutex.Lock()
		c.confirmationMap[-status.MessageID] = status
		c.confirmationMutex.Unlock()
	}

	return status, nil
}

// retryFailedMessages periodically retries messages that failed to send
func (c *Client) retryFailedMessages() {
	for {
		select {
		case <-c.done:
			return

		case <-c.retryTicker.C:
			c.confirmationMutex.Lock()

			for msgID, status := range c.confirmationMap {
				if status.GetStatus() == "failed" && status.RetryCount < status.MaxRetries {
					// Attempt retry
					msg := tgbotapi.NewMessage(status.UserID, "Your file is ready!")
					msg.ParseMode = tgbotapi.ModeMarkdown

					_, err := c.bot.Send(msg)
					if err != nil {
						retryCount := status.IncrementRetry()
						logger.Warn("Retry failed for message",
							zap.Int("message_id", msgID),
							zap.Int64("chat_id", status.UserID),
							zap.Int("attempt", retryCount),
							zap.Error(err),
						)
					} else {
						status.SetStatus("sent")
						logger.Info("Message resent successfully after retry",
							zap.Int("message_id", msgID),
							zap.Int64("chat_id", status.UserID),
						)
					}
				}
			}

			c.confirmationMutex.Unlock()
		}
	}
}

// GetConfirmationStatus returns the status of a sent message
func (c *Client) GetConfirmationStatus(messageID int) *models.ConfirmationStatus {
	c.confirmationMutex.RLock()
	defer c.confirmationMutex.RUnlock()

	return c.confirmationMap[messageID]
}

// DownloadFile downloads a file from Telegram
func (c *Client) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	fileConfig := tgbotapi.FileConfig{
		FileID: fileID,
	}

	file, err := c.bot.GetFile(fileConfig)
	if err != nil {
		return fmt.Errorf("failed to get file from telegram: %w", err)
	}

	// Download file
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(file.Link(c.bot.Token))
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Save to destination
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read file content: %w", err)
	}

	err = os.WriteFile(destPath, out, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	logger.Info("File downloaded from Telegram",
		zap.String("file_id", fileID),
		zap.String("dest_path", destPath),
		zap.Int64("size", int64(len(out))),
	)

	return nil
}

// Close closes the Telegram client and cleanup resources
func (c *Client) Close() {
	c.retryTicker.Stop()
	close(c.done)

	logger.Info("Telegram client closed")
}

// GetBotUsername returns the username of the bot
func (c *Client) GetBotUsername() (string, error) {
	me, err := c.bot.GetMe()
	if err != nil {
		return "", err
	}
	return me.UserName, nil
}
