package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const heartbeatFile = "telegram-bridge.txt"

// startHeartbeat launches a goroutine that periodically writes a status file
// to choresDir/telegram-bridge.txt with current connection state.
func startHeartbeat(ctx context.Context, choresDir string, interval time.Duration, stats *Stats) {
	if err := os.MkdirAll(choresDir, 0755); err != nil {
		log.Printf("Failed to create chores dir %s: %v", choresDir, err)
		return
	}

	path := filepath.Join(choresDir, heartbeatFile)

	// Write initial heartbeat
	writeHeartbeat(path, stats, "online")

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			writeHeartbeat(path, stats, "offline")
			return
		case <-ticker.C:
			writeHeartbeat(path, stats, "online")
		}
	}
}

func writeHeartbeat(path string, stats *Stats, status string) {
	snap := stats.Snapshot()
	now := time.Now()
	uptime := now.Sub(snap.StartTime).Round(time.Second)

	var chatsStr string
	if len(snap.Chats) > 0 {
		var parts []string
		// Sort by chat ID for stable output
		ids := make([]int64, 0, len(snap.Chats))
		for id := range snap.Chats {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			parts = append(parts, fmt.Sprintf("%d (%s)", id, snap.Chats[id]))
		}
		chatsStr = strings.Join(parts, ", ")
	} else {
		chatsStr = "none"
	}

	var summary string
	if status == "offline" {
		summary = fmt.Sprintf("Stopped at %s. %d messages processed today.", now.Format("15:04"), snap.MessagesToday)
	} else {
		summary = fmt.Sprintf("Online since %s. %d messages processed today.", snap.StartTime.Format("15:04"), snap.MessagesToday)
	}

	var body string
	if status == "online" {
		body = "Telegram bridge is online. Polling for messages."
	} else {
		body = "Telegram bridge is offline."
	}

	content := fmt.Sprintf(`%s

---
[meta]
title: Telegram Bridge
status: %s
icon: plane
last_seen: %s
uptime: %s
poll_offset: %d
messages_today: %d
connected_chats: %s
summary: %s
`, body, status, now.Format("2006-01-02 15:04"), formatDuration(uptime), snap.PollOffset, snap.MessagesToday, chatsStr, summary)

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		log.Printf("Failed to write heartbeat: %v", err)
	}
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
