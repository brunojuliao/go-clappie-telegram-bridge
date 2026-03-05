package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func writeMessage(dirtyDir string, u Update) error {
	msg := u.Message
	ts := time.Unix(msg.Date, 0).Format("2006-01-02 15:04")

	from := displayName(msg.From)
	username := ""
	if msg.From != nil && msg.From.Username != "" {
		username = msg.From.Username
	}

	content := fmt.Sprintf(`%s

---
[meta]
source: telegram
source_id: telegram-%d
chat_id: %d
from: %s
username: %s
created: %s
`, msg.Text, msg.MessageID, msg.Chat.ID, from, username, ts)

	filename := fmt.Sprintf("telegram-%d.txt", u.UpdateID)
	path := filepath.Join(dirtyDir, filename)

	return os.WriteFile(path, []byte(content), 0644)
}

// processUpdates writes messages to dirty/ and notifies Claude.
// Handles batching: if 3+ messages from the same sender arrive in one poll cycle,
// sends a consolidated notification instead of spamming the chat.
func processUpdates(updates []Update, dirtyDir, targetPane string, stats *Stats, allowedSenders map[int64]bool) {
	var accepted []Update

	for _, u := range updates {
		if u.Message == nil || u.Message.Text == "" {
			continue
		}
		if !isSenderAllowed(u.Message.From, allowedSenders) {
			continue
		}
		accepted = append(accepted, u)
	}

	// Write all to dirty/ and update stats
	for _, u := range accepted {
		if err := writeMessage(dirtyDir, u); err != nil {
			fmt.Printf("Error writing message %d: %v\n", u.UpdateID, err)
		}
		chatName := displayName(u.Message.From)
		stats.RecordMessage(u.Message.Chat.ID, chatName)
	}

	// Notify Claude via tmux
	if targetPane == "" || len(accepted) == 0 {
		return
	}

	if len(accepted) >= 3 {
		// Batch: group by sender
		senderCounts := make(map[int64]int)
		var lastFrom *User
		for _, u := range accepted {
			if u.Message.From != nil {
				senderCounts[u.Message.From.ID]++
				lastFrom = u.Message.From
			}
		}

		if len(senderCounts) == 1 && lastFrom != nil {
			// All from same sender — use last message's chat ID
			chatID := accepted[len(accepted)-1].Message.Chat.ID
			msg := formatBatchMessage(len(accepted), lastFrom, chatID, dirtyDir)
			notifyClaude(targetPane, msg)
		} else {
			// Multiple senders
			msg := fmt.Sprintf("[go-clappie] Telegram → %d new messages (see %s/)", len(accepted), dirtyDir)
			notifyClaude(targetPane, msg)
		}
	} else {
		// Send individual notifications
		for _, u := range accepted {
			msg := formatTelegramMessage(u.Message.From, u.Message.Text, u.UpdateID, u.Message.Chat.ID, dirtyDir)
			notifyClaude(targetPane, msg)
		}
	}
}
