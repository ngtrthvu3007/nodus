package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "go-nodus/internal/apidocs"
	"go-nodus/internal/config"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
	"go-nodus/internal/modules/auth"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
)

type app struct {
	db          *gorm.DB
	server      *http.Server
	authService *auth.Service
}

func newApp(cfg config.Config) (*app, error) {
	database, err := openDB(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	built := buildModules(database, cfg.AllowedOrigin, newMailSender(cfg.SMTP), cfg.OAuth)
	router := httpx.NewRouter(cfg.AllowedOrigin, built.authenticate, built.modules...)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// NewRouter trusts no proxy; behind a reverse proxy its address must be listed, or every client shares its IP.
	if len(cfg.TrustedProxies) > 0 {
		err = router.SetTrustedProxies(cfg.TrustedProxies)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("TRUSTED_PROXIES: %w", err), (&app{db: database}).closeDB())
		}
	}

	return &app{
		db:          database,
		authService: built.authService,
		server: &http.Server{
			Addr:              ":" + cfg.Port,
			Handler:           router,
			ReadHeaderTimeout: readHeaderTimeout,
		},
	}, nil
}

func (application *app) run(ctx context.Context) error {
	// Stops with the server: ctx ends on SIGINT/SIGTERM.
	go runCleanup(ctx, "ended sessions", application.authService.DeleteEndedSessions)
	go runCleanup(ctx, "ended email links", application.authService.DeleteEndedEmailTokens)

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", application.server.Addr)
		slog.Info("api docs", "url", "http://localhost"+application.server.Addr+"/swagger/index.html")
		serveErr <- application.server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		application.authService.WaitBackground()
		return errors.Join(err, application.closeDB())
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	shutdownErr := application.server.Shutdown(shutdownCtx)
	// Requests that already answered (forgot password, register) may still be sending their email and need the DB.
	application.authService.WaitBackground()

	return errors.Join(shutdownErr, application.closeDB())
}

func (application *app) closeDB() error {
	sqlDB, err := application.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// newMailSender sends over SMTP, or only writes the emails, one-time links included, to the log when SMTP_HOST is not
// set (local development).
func newMailSender(smtpConfig config.SMTP) mail.Sender {
	if smtpConfig.Host == "" {
		slog.Warn("SMTP_HOST is not set: emails are written to the log, not sent")
		return mail.LogSender{}
	}

	return mail.SMTPSender{
		Host:     smtpConfig.Host,
		Port:     smtpConfig.Port,
		Username: smtpConfig.Username,
		Password: smtpConfig.Password,
		From:     smtpConfig.From,
	}
}

func openDB(databaseURL string) (*gorm.DB, error) {
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		// Unique violations become gorm.ErrDuplicatedKey.
		TranslateError: true,
		// Log slow queries and errors only.
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return database, nil
}
