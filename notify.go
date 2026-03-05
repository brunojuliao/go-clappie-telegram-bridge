package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

// notifyClaude sends a [go-clappie] prefixed message to the Claude chat pane via tmux.
// If tmux send-keys fails, the error is logged but not fatal.
func notifyClaude(targetPane, message string) {
	if targetPane == "" {
		return
	}

	// Shell-escape for tmux send-keys: use literal mode (-l) to avoid
	// interpreting special characters, then send Enter separately.
	cmd := exec.Command("tmux", "send-keys", "-t", targetPane, "-l", message)
	if err := cmd.Run(); err != nil {
		log.Printf("tmux send-keys failed: %v", err)
		return
	}

	// Send Enter to submit
	enter := exec.Command("tmux", "send-keys", "-t", targetPane, "Enter")
	if err := enter.Run(); err != nil {
		log.Printf("tmux send-keys Enter failed: %v", err)
	}
}

// formatTelegramMessage builds the [go-clappie] message string for a single message.
func formatTelegramMessage(from *User, text string, updateID int, chatID int64, dirtyDir string) string {
	name := displayName(from)
	username := ""
	if from != nil && from.Username != "" {
		username = " (@" + from.Username + ")"
	}

	// Collapse multi-line to single line
	text = strings.ReplaceAll(text, "\r\n", " | ")
	text = strings.ReplaceAll(text, "\n", " | ")

	// Truncate long messages
	const maxLen = 500
	if len(text) > maxLen {
		text = text[:maxLen] + fmt.Sprintf("... (truncated, see %s/telegram-%d.txt)", dirtyDir, updateID)
	}

	return fmt.Sprintf("[go-clappie] Telegram [chat:%d] → %s%s: %s", chatID, name, username, text)
}

// formatBatchMessage builds a consolidated [go-clappie] message for multiple messages.
func formatBatchMessage(count int, from *User, chatID int64, dirtyDir string) string {
	name := displayName(from)
	return fmt.Sprintf("[go-clappie] Telegram [chat:%d] → %d new messages from %s (see %s/)", chatID, count, name, dirtyDir)
}

// detectChatPane determines the tmux target pane for Claude.
// Uses TMUX_CHAT_PANE env var if set, otherwise auto-detects.
func detectChatPane() string {
	if pane := os.Getenv("TMUX_CHAT_PANE"); pane != "" {
		return pane
	}

	// Auto-detect: find the pane running claude
	out, err := exec.Command("tmux", "list-panes", "-a", "-F", "#{session_name}:#{window_index}.#{pane_index} #{pane_current_command}").Output()
	if err != nil {
		log.Printf("tmux list-panes failed (set TMUX_CHAT_PANE manually): %v", err)
		return ""
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.Contains(lower, "claude") || strings.Contains(lower, "node") || strings.Contains(lower, "winpty") {
			parts := strings.SplitN(line, " ", 2)
			if len(parts) >= 1 {
				log.Printf("Auto-detected Claude pane: %s", parts[0])
				return parts[0]
			}
		}
	}

	// Fallback: first pane of current session
	// Use #S (short format) instead of #{session_name} — MSYS2 strips curly braces from arguments
	if sessionOut, err := exec.Command("tmux", "display-message", "-p", "#S:0.0").Output(); err == nil {
		pane := strings.TrimSpace(string(sessionOut))
		if pane != "" {
			log.Printf("Falling back to default pane: %s", pane)
			return pane
		}
	}

	log.Println("Could not detect Claude pane (set TMUX_CHAT_PANE manually)")
	return ""
}
