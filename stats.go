package main

import (
	"sync"
	"time"
)

// Stats tracks shared counters for the heartbeat and poller.
type Stats struct {
	mu            sync.Mutex
	startTime     time.Time
	messagesToday int
	lastReset     time.Time
	chats         map[int64]string // chat_id → display name
	pollOffset    int
}

func NewStats() *Stats {
	now := time.Now()
	return &Stats{
		startTime: now,
		lastReset: midnight(now),
		chats:     make(map[int64]string),
	}
}

func (s *Stats) RecordMessage(chatID int64, displayName string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reset counter at midnight
	now := time.Now()
	if now.Sub(s.lastReset) >= 24*time.Hour {
		s.messagesToday = 0
		s.lastReset = midnight(now)
	}

	s.messagesToday++
	s.chats[chatID] = displayName
}

func (s *Stats) SetOffset(offset int) {
	s.mu.Lock()
	s.pollOffset = offset
	s.mu.Unlock()
}

// Snapshot returns a copy of the current stats for reading.
type StatsSnapshot struct {
	StartTime     time.Time
	MessagesToday int
	Chats         map[int64]string
	PollOffset    int
}

func (s *Stats) Snapshot() StatsSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reset counter at midnight
	now := time.Now()
	if now.Sub(s.lastReset) >= 24*time.Hour {
		s.messagesToday = 0
		s.lastReset = midnight(now)
	}

	chats := make(map[int64]string, len(s.chats))
	for k, v := range s.chats {
		chats[k] = v
	}

	return StatsSnapshot{
		StartTime:     s.startTime,
		MessagesToday: s.messagesToday,
		Chats:         chats,
		PollOffset:    s.pollOffset,
	}
}

func midnight(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
