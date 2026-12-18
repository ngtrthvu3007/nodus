package main

import (
	"context"
	"log/slog"
	"time"
)

// Sessions of users who never come back are deleted on this schedule; a returning user's are also deleted at login.
const sessionCleanupInterval = time.Hour

// Used and expired email links are deleted on this schedule.
const emailTokenCleanupInterval = time.Hour

// runEvery calls job every interval until ctx ends (shutdown). The first run is after one interval, not at start.
func runEvery(ctx context.Context, interval time.Duration, job func(context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			job(ctx)
		}
	}
}

func (application *app) deleteEndedSessions(ctx context.Context) {
	removed, err := application.authService.DeleteEndedSessions(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "session cleanup failed", "err", err)
		return
	}

	if removed > 0 {
		slog.InfoContext(ctx, "ended sessions deleted", "count", removed)
	}
}

func (application *app) deleteEndedEmailTokens(ctx context.Context) {
	removed, err := application.authService.DeleteEndedEmailTokens(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "email link cleanup failed", "err", err)
		return
	}

	if removed > 0 {
		slog.InfoContext(ctx, "ended email links deleted", "count", removed)
	}
}
