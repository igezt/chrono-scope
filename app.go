package main

import (
	"chrono-scope/internal"
	"context"
	"time"
)

// App struct
type App struct {
	ctx          context.Context
	usageTracker *internal.UsageTracker
	usageFinder  internal.UsageFinder
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.usageTracker = internal.NewUsageTracker(ctx)
	a.usageFinder = internal.NewWindowsUsageFinder()
	a.usageFinder.StartGeneratingUsageEvents(time.Millisecond*500, a.usageTracker.UsageEventChannel, ctx)
}

// Greet returns a greeting for the given name
func (a *App) GetUsages() []internal.Usage {
	return a.usageTracker.GetAllUsages()
}
