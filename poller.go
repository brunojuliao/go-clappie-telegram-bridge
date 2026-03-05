package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type TelegramResponse struct {
	OK     bool     `json:"ok"`
	Result []Update `json:"result"`
}

type Update struct {
	UpdateID int      `json:"update_id"`
	Message  *Message `json:"message,omitempty"`
}

type Message struct {
	MessageID int    `json:"message_id"`
	Date      int64  `json:"date"`
	Text      string `json:"text"`
	Chat      Chat   `json:"chat"`
	From      *User  `json:"from,omitempty"`
}

type Chat struct {
	ID    int64  `json:"id"`
	Title string `json:"title,omitempty"`
	Type  string `json:"type"`
}

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

func poll(ctx context.Context, token, dirtyDir, offsetFile string, stats *Stats, targetPane string, allowedSenders map[int64]bool) {
	client := &http.Client{Timeout: 35 * time.Second}
	offset := loadOffset(offsetFile)
	stats.SetOffset(offset)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		updates, err := getUpdates(ctx, client, token, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("Error fetching updates: %v (retrying in 5s)", err)
			select {
			case <-time.After(5 * time.Second):
			case <-ctx.Done():
				return
			}
			continue
		}

		if len(updates) > 0 {
			// Log ignored messages before processing
			for _, u := range updates {
				if u.Message != nil && u.Message.From != nil && !isSenderAllowed(u.Message.From, allowedSenders) {
					log.Printf("Ignored message from unauthorized sender: %s (id=%d)", displayName(u.Message.From), u.Message.From.ID)
				}
			}

			processUpdates(updates, dirtyDir, targetPane, stats, allowedSenders)

			// Advance offset past all received updates
			offset = updates[len(updates)-1].UpdateID + 1
			stats.SetOffset(offset)
			saveOffset(offsetFile, offset)

			// Log accepted messages
			for _, u := range updates {
				if u.Message != nil && u.Message.Text != "" && isSenderAllowed(u.Message.From, allowedSenders) {
					log.Printf("Wrote message from %s: %s", displayName(u.Message.From), truncate(u.Message.Text, 50))
				}
			}
		}
	}
}

func isSenderAllowed(from *User, allowed map[int64]bool) bool {
	if len(allowed) == 0 {
		return true
	}
	if from == nil {
		return false
	}
	return allowed[from.ID]
}

func getUpdates(ctx context.Context, client *http.Client, token string, offset int) ([]Update, error) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=30&allowed_updates=[\"message\"]", token, offset)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result TelegramResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	if !result.OK {
		return nil, fmt.Errorf("telegram API error: %s", string(body))
	}

	return result.Result, nil
}

func loadOffset(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return n
}

func saveOffset(path string, offset int) {
	os.WriteFile(path, []byte(strconv.Itoa(offset)), 0644)
}

func displayName(u *User) string {
	if u == nil {
		return "unknown"
	}
	name := u.FirstName
	if u.LastName != "" {
		name += " " + u.LastName
	}
	return name
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
