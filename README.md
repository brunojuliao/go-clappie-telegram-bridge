# telegram-bridge

Companion to [go-clappie](https://github.com/brunojuliao/go-clappie) — the personal assistant framework that runs inside tmux with Claude Code.

This bridge connects Telegram to go-clappie's file-based ecosystem: incoming messages land in `notifications/dirty/`, Claude is notified via tmux, and replies written to `notifications/outbox/` are sent back through the Telegram Bot API. Zero external dependencies, single binary, runs alongside Claude in a tmux session.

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
| `DIRTY_DIR` | No | `notifications/dirty` | Path where incoming notification files are written |
| `OUTBOX_DIR` | No | `notifications/outbox` | Path to watch for outgoing reply files |
| `CHORES_DIR` | No | `chores/bots` | Path where the heartbeat status file is written |
| `TMUX_CHAT_PANE` | No | auto-detect | tmux pane target for Claude notifications (e.g. `main:0.0`) |
| `HEARTBEAT_INTERVAL` | No | `60` | Seconds between heartbeat status file updates |

### 4. Run

```bash
# Set your bot token
export TELEGRAM_BOT_TOKEN="123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"

# Restrict to your Telegram user ID (recommended)
export ALLOWED_SENDERS="123456789"

# Run from the go-clappie project root (so paths resolve correctly)
./telegram-bridge.exe
```

Or with all options:

```bash
export TELEGRAM_BOT_TOKEN="..."
export ALLOWED_SENDERS="123456789,987654321"
export DIRTY_DIR="/c/Users/you/notifications/dirty"
export CHORES_DIR="/c/Users/you/chores/bots"
export TMUX_CHAT_PANE="main:0.0"
export HEARTBEAT_INTERVAL="30"
./telegram-bridge.exe
```

To find your Telegram user ID, message [@userinfobot](https://t.me/userinfobot) on Telegram.

### 5. Stop

Press `Ctrl+C` for graceful shutdown. The heartbeat file will be updated to `status: offline`.

## How It Works

### Polling

- Uses Telegram's [long-polling](https://core.telegram.org/bots/api#getupdates) (`getUpdates` with 30s timeout)
- Returns immediately when a message arrives — effectively real-time
- Tracks the last processed update ID in `offset.txt` to avoid duplicates across restarts

### Message Processing (Incoming)

- Writes each message as a `.txt` file into the dirty directory (audit trail)
- Notifies Claude via `tmux send-keys` with the message content and chat ID
- Messages from unauthorized senders are silently ignored

### Reply Processing (Outgoing)

The bridge watches `notifications/outbox/` every 2 seconds for reply files. When found:
1. Parses the file (message body + `[meta]` block with `chat_id`)
2. Sends the message via Telegram's `sendMessage` API
3. Deletes the file on success

Reply file format:

```
Your reply text here.

---
[meta]
chat_id: 67890
reply_to: 12345
```

- `chat_id` (required): which Telegram chat to send to
- `reply_to` (optional): message ID to thread the reply to

### Batching

When 3 or more messages arrive in a single poll cycle:
- **Same sender**: consolidated notification like `[go-clappie] Telegram → 5 new messages from John (see notifications/dirty/)`
- **Multiple senders**: consolidated notification like `[go-clappie] Telegram → 5 new messages (see notifications/dirty/)`

For 1-2 messages, each gets an individual notification.

### Heartbeat

Periodically writes a status file to `chores/bots/telegram-bridge.txt` with:
- Connection status (`online`/`offline`)
- Uptime, poll offset, messages processed today
- Connected chat IDs

On graceful shutdown (`Ctrl+C`), the heartbeat is updated to `status: offline`.

### Claude Pane Auto-Detection

The bridge auto-detects which tmux pane Claude is running in by scanning `tmux list-panes` for processes named `claude` or `node`. Override with `TMUX_CHAT_PANE` if auto-detection fails.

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

## Heartbeat Format

The heartbeat file `chores/bots/telegram-bridge.txt`:

```
Telegram bridge is online. Polling for messages.

---
[meta]
title: Telegram Bridge
status: online
icon: plane
last_seen: 2026-03-05 14:30
uptime: 2h15m
poll_offset: 12345
messages_today: 42
connected_chats: 67890 (John Doe)
summary: Online since 12:15. 42 messages processed today.
```

## Architecture

```
┌────────────┐   long-poll    ┌───────────────┐
│  Telegram   │◄─────────────►│ telegram-bridge│
│  Bot API    │               │   (this app)  │
└────────────┘               └──┬──┬──┬───────┘
                                │  │  │
              ┌─────────────────┘  │  └─────────────────┐
              ▼                    ▼                     ▼
     notifications/dirty/   chores/bots/       notifications/outbox/
     telegram-<id>.txt    telegram-bridge.txt   reply-<ts>.txt
     (incoming messages)    (heartbeat)         (outgoing replies)
              │                                        ▲
              ▼                                        │
      tmux send-keys ──► Claude pane ──► writes reply files
      [go-clappie] Telegram [chat:123] → ...
```

## Go-Clappie Integration

- The notification processor picks up files from `notifications/dirty/`, curates them, and moves the results to `notifications/clean/` for display in the notifications view.
- The heartbeat file appears in the go-clappie heartbeat/chores display.
- Claude receives real-time notifications via tmux send-keys and can read the full messages from the dirty directory.
- Claude replies by writing files to `notifications/outbox/`, which the bridge sends via Telegram.

### Claude Skill

The telegram-bot skill is bundled with [go-clappie](https://github.com/brunojuliao/go-clappie) and installed automatically by `go-clappie init`. It teaches Claude how to handle Telegram messages: respond to `[go-clappie] Telegram` notifications by writing outbox files with the correct `chat_id`, keeping messages short, plain text, and conversational.

A reference copy of the skill is also included at `skill/SKILL.md` in this repo.

### Running with Claude via .bashrc

Add this to your `.bashrc` to launch Claude and telegram-bridge together in a single tmux session:

```bash
go-clappie() {
  if [[ $# -eq 0 ]]; then
    cd ~ && \
    tmux new-session -d -s clappie "winpty claude" && \
    tmux new-window -d -t clappie -n bridge "./telegram-bridge.exe" && \
    tmux attach -t clappie:0
  elif [[ -z "$TMUX" ]]; then
    echo "Start go-clappie first: go-clappie"
  else
    command go-clappie "$@"
  fi
}
```

- `go-clappie` (no args) — starts a tmux session with Claude in window 0 and telegram-bridge in window 1 (background)
- `go-clappie <cmd>` (inside tmux) — forwards to the `go-clappie` binary as usual
- Switch to the bridge window with `Ctrl+B, n` or `Ctrl+B, 1` to check logs
- Adjust the path to `telegram-bridge.exe` as needed (absolute path is safest)

You can inline env vars in the bridge command if you prefer not to export them:

```bash
tmux new-window -d -t clappie -n bridge \
  "TELEGRAM_BOT_TOKEN=... ALLOWED_SENDERS=... ./telegram-bridge.exe"
```

## Zero Dependencies

Go standard library only — no external dependencies.
