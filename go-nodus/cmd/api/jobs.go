package main

import (
	"context"
	"log/slog"
	"time"
)

// Sessions of users who never come back, and used or expired email links, are deleted on this schedule; a returning
// user's sessions are also deleted at login.
const cleanupInterval = time.Hour

// runCleanup calls deleteEnded every cleanupInterval until ctx ends (shutdown); name says what it deletes, for the log.
// The first run is after one interval, not at start.
func runCleanup(ctx context.Context, name string, deleteEnded func(context.Context) (int64, error)) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			removed, err := deleteEnded(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "cleanup failed", "of", name, "err", err)
			} else if removed > 0 {
				slog.InfoContext(ctx, "cleanup done", "of", name, "count", removed)
			}
		}
	}
}
