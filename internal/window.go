package internal

import "time"

type Window struct {
	key            string
	startTimestamp time.Time
	isEmpty        bool
}

func NewEmptyWindow() Window {
	return Window{
		key:            "",
		startTimestamp: time.Now(),
		isEmpty:        true,
	}
}

func NewActiveWindow(key string, timestamp time.Time) Window {
	return Window{
		key:            key,
		startTimestamp: timestamp,
		isEmpty:        false,
	}
}

func (window *Window) IsEmpty() bool {
	return window.isEmpty
}

func (window *Window) IsEqual(other Window) bool {
	return window.key == other.key
}
