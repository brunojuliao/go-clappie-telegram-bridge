package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// startOutboxWatcher polls the outbox directory for response files,
// sends them via the Telegram API, and deletes them on success.
func startOutboxWatcher(ctx context.Context, outboxDir, token string, interval time.Duration) {
	if err := os.MkdirAll(outboxDir, 0755); err != nil {
		log.Printf("Failed to create outbox dir %s: %v", outboxDir, err)
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processOutbox(outboxDir, token)
		}
	}
}

func processOutbox(dir, token string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if err := processOutboxFile(path, token); err != nil {
			log.Printf("Error processing outbox file %s: %v", entry.Name(), err)
		} else {
			log.Printf("Sent reply to Telegram (file: %s)", entry.Name())
			os.Remove(path)
		}
	}
}

func processOutboxFile(path, token string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	body, chatID, replyTo, err := parseOutboxFile(string(data))
	if err != nil {
		return err
	}

	return sendTelegramMessage(token, chatID, body, replyTo)
}

func parseOutboxFile(content string) (body string, chatID int64, replyTo int, err error) {
	parts := strings.SplitN(content, "\n---\n", 2)
	if len(parts) < 2 {
		return "", 0, 0, fmt.Errorf("missing --- separator")
	}

	body = strings.TrimSpace(parts[0])
	if body == "" {
		return "", 0, 0, fmt.Errorf("empty message body")
	}

	meta := parts[1]
	for _, line := range strings.Split(meta, "\n") {
		line = strings.TrimSpace(line)
		if line == "[meta]" || line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		switch key {
		case "chat_id":
			chatID, err = strconv.ParseInt(val, 10, 64)
			if err != nil {
				return "", 0, 0, fmt.Errorf("invalid chat_id: %s", val)
			}
		case "reply_to":
			replyTo, err = strconv.Atoi(val)
			if err != nil {
				return "", 0, 0, fmt.Errorf("invalid reply_to: %s", val)
			}
		}
	}

	if chatID == 0 {
		return "", 0, 0, fmt.Errorf("missing chat_id in meta")
	}

	return body, chatID, replyTo, nil
}

type sendMessageRequest struct {
	ChatID          int64            `json:"chat_id"`
	Text            string           `json:"text"`
	ReplyParameters *replyParameters `json:"reply_parameters,omitempty"`
}

type replyParameters struct {
	MessageID int `json:"message_id"`
}

func sendTelegramMessage(token string, chatID int64, text string, replyTo int) error {
	payload := sendMessageRequest{
		ChatID: chatID,
		Text:   text,
	}
	if replyTo > 0 {
		payload.ReplyParameters = &replyParameters{MessageID: replyTo}
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	resp, err := http.Post(url, "application/json", bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error (%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}
