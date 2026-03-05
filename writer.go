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
