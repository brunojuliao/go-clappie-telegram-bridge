package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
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

	log.Printf("telegram-bridge started (dirty_dir=%s)", dirtyDir)
	poll(ctx, token, dirtyDir, offsetFile)
	log.Println("telegram-bridge stopped")
}
