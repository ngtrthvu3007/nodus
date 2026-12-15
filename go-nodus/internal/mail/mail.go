// Package mail sends plain-text emails: over SMTP, or to the log when no SMTP server is set (local development).
package mail

import (
	"context"
	"log/slog"
)

type Message struct {
	To      string
	Subject string
	Text    string
}

type Sender interface {
	Send(ctx context.Context, message Message) error
}

// LogSender writes each email to the log instead of sending it. Local development only: the log then holds the
// one-time links.
type LogSender struct{}

func (LogSender) Send(ctx context.Context, message Message) error {
	slog.InfoContext(ctx, "email not sent, SMTP_HOST is not set", "subject", message.Subject, "text", message.Text)
	return nil
}
