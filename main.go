package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	dirtyDir := os.Getenv("DIRTY_DIR")
	if dirtyDir == "" {
		dirtyDir = filepath.Join("notifications", "dirty")
	}

	choresDir := os.Getenv("CHORES_DIR")
	if choresDir == "" {
		choresDir = filepath.Join("chores", "bots")
	}

	outboxDir := os.Getenv("OUTBOX_DIR")
	if outboxDir == "" {
		outboxDir = filepath.Join("notifications", "outbox")
	}

	allowedSenders := parseAllowedSenders(os.Getenv("ALLOWED_SENDERS"))

	heartbeatInterval := 60 * time.Second
	if raw := os.Getenv("HEARTBEAT_INTERVAL"); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			heartbeatInterval = time.Duration(secs) * time.Second
		}
	}

	if err := os.MkdirAll(dirtyDir, 0755); err != nil {
		log.Fatalf("Failed to create dirty directory %s: %v", dirtyDir, err)
	}

	// Offset file sits next to the binary
	offsetFile := "offset.txt"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown on SIGINT/SIGTERM
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		log.Println("Shutting down...")
		cancel()
	}()

	stats := NewStats()
	targetPane := detectChatPane()

	// Start background goroutines
	go startHeartbeat(ctx, choresDir, heartbeatInterval, stats)
	go startOutboxWatcher(ctx, outboxDir, token, 2*time.Second)

	if len(allowedSenders) > 0 {
		ids := make([]int64, 0, len(allowedSenders))
		for id := range allowedSenders {
			ids = append(ids, id)
		}
		log.Printf("telegram-bridge started (dirty_dir=%s, outbox_dir=%s, chores_dir=%s, allowed_senders=%v, target_pane=%s)", dirtyDir, outboxDir, choresDir, ids, targetPane)
	} else {
		log.Printf("telegram-bridge started (dirty_dir=%s, outbox_dir=%s, chores_dir=%s, allowed_senders=all, target_pane=%s)", dirtyDir, outboxDir, choresDir, targetPane)
	}

	poll(ctx, token, dirtyDir, offsetFile, stats, targetPane, allowedSenders)
	log.Println("telegram-bridge stopped")
}

// parseAllowedSenders parses a comma-separated list of Telegram user IDs.
func parseAllowedSenders(raw string) map[int64]bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	allowed := make(map[int64]bool)
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			allowed[id] = true
		}
	}
	return allowed
}
