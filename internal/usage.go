package internal

import (
	"fmt"
	"time"
)

type Usage struct {
	MillisecondsElapsed int64
	Key                 string
}

func NewUsage(key string) *Usage {
	return &Usage{
		Key:                 key,
		MillisecondsElapsed: 0,
	}
}

func (usage *Usage) AddMilliseconds(elapsedTime int64) {
	usage.MillisecondsElapsed += elapsedTime
}

func (u *Usage) String() string {
	return fmt.Sprintf("%-25s %10s (%d ms)",
		u.Key,
		formatDuration(u.MillisecondsElapsed),
		u.MillisecondsElapsed,
	)
}

func formatDuration(ms int64) string {
	d := time.Duration(ms) * time.Millisecond

	h := d / time.Hour
	d %= time.Hour

	m := d / time.Minute
	d %= time.Minute

	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
