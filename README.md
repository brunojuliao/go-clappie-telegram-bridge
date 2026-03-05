# telegram-bridge

Lightweight Telegram-to-Go-Clappie bridge. Long-polls the Telegram Bot API and writes incoming messages as notification files for Go-Clappie to process.

## Setup

### 1. Create a Telegram Bot

1. Open Telegram and message [@BotFather](https://t.me/BotFather)
2. Send `/newbot` and follow the prompts
3. Copy the bot token (e.g. `123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11`)

### 2. Build

On a Linux box with Go installed:

```bash
GOOS=windows GOARCH=amd64 go build -o telegram-bridge.exe .
```

Copy `telegram-bridge.exe` to your Windows machine.

### 3. Configure

| Environment Variable | Required | Default | Description |
|---------------------|----------|---------|-------------|
| `TELEGRAM_BOT_TOKEN` | Yes | — | Bot token from BotFather |
| `ALLOWED_SENDERS` | No | — (all allowed) | Comma-separated Telegram user IDs. Only messages from these users are processed; all others are silently ignored. |
| `DIRTY_DIR` | No | `notifications/dirty` | Path where notification files are written |

### 4. Run

```bash
# Set your bot token
export TELEGRAM_BOT_TOKEN="123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"

# Restrict to your Telegram user ID (recommended)
export ALLOWED_SENDERS="123456789"

# Run from the go-clappie project root (so DIRTY_DIR resolves correctly)
./telegram-bridge.exe
```

Or with multiple allowed senders and a custom dirty directory:

```bash
export ALLOWED_SENDERS="123456789,987654321"
export DIRTY_DIR="/c/Users/you/notifications/dirty"
./telegram-bridge.exe
```

To find your Telegram user ID, message [@userinfobot](https://t.me/userinfobot) on Telegram.

### 5. Stop

Press `Ctrl+C` for graceful shutdown.

## How It Works

- Uses Telegram's [long-polling](https://core.telegram.org/bots/api#getupdates) (`getUpdates` with 30s timeout)
- Returns immediately when a message arrives — effectively real-time
- Writes each message as a `.txt` file into the dirty directory
- Tracks the last processed update ID in `offset.txt` to avoid duplicates across restarts
- Zero external dependencies — Go standard library only

## Output Format

Each message becomes a file like `telegram-<update_id>.txt`:

```
Hello from Telegram!

---
[meta]
source: telegram
source_id: telegram-12345
chat_id: 67890
from: John Doe
username: johndoe
created: 2026-03-05 14:30
```

## Go-Clappie Integration

The notification processor picks up files from `notifications/dirty/`, curates them, and moves the results to `notifications/clean/` for display in the notifications view.
