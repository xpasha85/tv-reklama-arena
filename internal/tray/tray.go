package tray

import "context"

// Callbacks connects system tray actions to the application lifecycle.
type Callbacks struct {
	Tooltip       string
	OnOpen        func()
	OnCheckUpdate func()
	CanQuit       func() bool
	OnQuit        func()
}

// Run starts the OS system tray icon loop (no-op waiting on ctx on non-Windows).
func Run(ctx context.Context, cb Callbacks) {
	runPlatform(ctx, cb)
}
