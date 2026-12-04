package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go-nodus/internal/config"
)

// @title						Nodus API
// @version					0.1
// @BasePath					/
// @description				Browser session: sign in with POST /auth/login on this page; the browser then sends the
// @description				nodus_session cookie by itself (Swagger 2.0 cannot declare a cookie, so it has no Authorize
// @description				button). Tools: Authorize with "Bearer nod_…", which only the routes marked with a lock accept.
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Personal access token, as "Bearer nod_…" (create one with POST /tokens).
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	application, err := newApp(cfg)
	if err != nil {
		return err
	}

	return application.run(ctx)
}
