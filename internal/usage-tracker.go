package internal

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

type UsageTracker struct {
	usages            map[string]*Usage
	activeWindow      Window
	UsageEventChannel chan UsageEvent
}

type UsageEvent struct {
	key       string
	timestamp time.Time
}

func NewUsageTracker(ctx context.Context) *UsageTracker {
	usageEventChannel := make(chan UsageEvent)
	usageTracker := UsageTracker{
		usages:            make(map[string]*Usage),
		activeWindow:      NewEmptyWindow(),
		UsageEventChannel: usageEventChannel,
	}

	go func() {
		for {
			select {
			case event := <-usageTracker.UsageEventChannel:
				eventIngestionErr := usageTracker.ingestEvent(event)
				if eventIngestionErr != nil {
					fmt.Printf("an error occured while ingesting the event: %s\n", eventIngestionErr.Error())
				}
				// fmt.Printf(usageTracker.String())
			case <-ctx.Done():
				return
			}
		}
	}()

	return &usageTracker
}

func (usageTracker *UsageTracker) GetAllUsages() []Usage {
	usages := make([]Usage, 0)

	for _, u := range usageTracker.usages {
		usages = append(usages, *u)
	}
	return usages
}

func (usageTracker *UsageTracker) ingestEvent(event UsageEvent) error {
	newActiveWindow := NewActiveWindow(event.key, event.timestamp)
	_, err := usageTracker.trySetNewActiveWindow(newActiveWindow)
	return err
}

func (usageTracker *UsageTracker) trySetNewActiveWindow(newWindow Window) (bool, error) {
	if hasActiveWindow := !usageTracker.activeWindow.IsEmpty(); !hasActiveWindow {
		usageTracker.SetActiveWindow(newWindow)
		return true, nil
	}

	usageTracker.updateDurationElapsed(newWindow.startTimestamp)
	usageTracker.SetActiveWindow(newWindow)

	return true, nil
}

func (usageTracker *UsageTracker) SetActiveWindow(newWindow Window) {
	usageTracker.activeWindow = newWindow
}

func (usageTracker *UsageTracker) calculateTimeElapsedForActiveWindow(endTimeStamp time.Time) int64 {
	startElapsedMiliseconds := usageTracker.activeWindow.startTimestamp.UnixMilli()
	endElapsedMiliseconds := endTimeStamp.UnixMilli()
	return endElapsedMiliseconds - startElapsedMiliseconds
}

func (usageTracker *UsageTracker) updateDurationElapsed(endTimestamp time.Time) bool {
	if usageTracker.activeWindow.IsEmpty() {
		return false
	}

	timeElapsed := usageTracker.calculateTimeElapsedForActiveWindow(endTimestamp)
	currentActiveWindowKey := usageTracker.activeWindow.key

	pastUsage, ok := usageTracker.usages[currentActiveWindowKey]
	if !ok {
		usageTracker.usages[currentActiveWindowKey] = NewUsage(currentActiveWindowKey)
		(*usageTracker.usages[currentActiveWindowKey]).AddMilliseconds(timeElapsed)
		return true
	}

	pastUsage.AddMilliseconds(timeElapsed)
	return true
}

func (ut *UsageTracker) String() string {
	var total int64
	var list []*Usage

	for _, u := range ut.usages {
		total += u.MillisecondsElapsed
		list = append(list, u)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].MillisecondsElapsed > list[j].MillisecondsElapsed
	})

	var b strings.Builder

	fmt.Fprintf(&b, "=== Usage Tracker ===\n")
	fmt.Fprintf(&b, "Active Window: %v\n", ut.activeWindow)
	fmt.Fprintf(&b, "Total Tracked: %s\n", formatDuration(total))
	fmt.Fprintf(&b, "----------------------------------------\n")

	for _, u := range list {
		fmt.Fprintf(&b, "%s\n", u.String())
	}

	return b.String()
}
