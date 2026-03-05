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

	allowedSenders := parseAllowedSenders(os.Getenv("ALLOWED_SENDERS"))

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

	if len(allowedSenders) > 0 {
		log.Printf("telegram-bridge started (dirty_dir=%s, allowed_senders=%v)", dirtyDir, allowedSenders)
	} else {
		log.Printf("telegram-bridge started (dirty_dir=%s, allowed_senders=all)", dirtyDir)
	}
	poll(ctx, token, dirtyDir, offsetFile, allowedSenders)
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
