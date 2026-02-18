package internal

import (
	"context"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type UsageFinder interface {
	StartGeneratingUsageEvents(interval time.Duration, outputEventsChan chan UsageEvent, ctx context.Context)
	generateUsageEvent() UsageEvent
}

type WindowsUsageFinder struct {
	procGetForegroundWindow      *windows.LazyProc
	procGetWindowThreadProcessId *windows.LazyProc
	procGetModuleBaseNameW       *windows.LazyProc
}

func NewWindowsUsageFinder() UsageFinder {
	return &WindowsUsageFinder{
		procGetForegroundWindow:      windows.NewLazySystemDLL("user32.dll").NewProc("GetForegroundWindow"),
		procGetWindowThreadProcessId: windows.NewLazySystemDLL("user32.dll").NewProc("GetWindowThreadProcessId"),
		procGetModuleBaseNameW:       windows.NewLazySystemDLL("psapi.dll").NewProc("GetModuleBaseNameW"),
	}
}

func (winUF *WindowsUsageFinder) StartGeneratingUsageEvents(interval time.Duration, outputEventsChan chan UsageEvent, ctx context.Context) {
	go func() {
		timer := time.NewTicker(interval)
		defer timer.Stop()
		for {
			select {
			case <-timer.C:
				outputEventsChan <- winUF.generateUsageEvent()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (winUF *WindowsUsageFinder) generateUsageEvent() UsageEvent {
	// 1️⃣ Get foreground window handle (HWND)
	hwnd, _, _ := winUF.procGetForegroundWindow.Call()
	if hwnd == 0 {
		return UsageEvent{
			key:       "",
			timestamp: time.Now(),
		}
	}

	// 2️⃣ Get process ID
	var pid uint32
	winUF.procGetWindowThreadProcessId.Call(
		hwnd,
		uintptr(unsafe.Pointer(&pid)),
	)

	if pid == 0 {
		return UsageEvent{
			key:       "",
			timestamp: time.Now(),
		}
	}

	// 3️⃣ Open process
	handle, err := windows.OpenProcess(
		windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ,
		false,
		pid,
	)
	if err != nil {
		return UsageEvent{
			key:       "",
			timestamp: time.Now(),
		}
	}
	defer windows.CloseHandle(handle)

	// 4️⃣ Get process base name
	buf := make([]uint16, 260)

	winUF.procGetModuleBaseNameW.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)

	processName := windows.UTF16ToString(buf)

	return UsageEvent{
		key:       processName,
		timestamp: time.Now(),
	}
}
