//go:build !windows

package tray

import "context"

func runPlatform(ctx context.Context, _ Callbacks) {
	<-ctx.Done()
}
