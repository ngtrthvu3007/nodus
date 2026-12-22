package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SMTPSender sends through an SMTP server over STARTTLS (port 587); a server without STARTTLS is refused, except on
// this machine (a local test server such as Mailpit). Implicit TLS (port 465) is not supported.
type SMTPSender struct {
	Host     string
	Port     string
	Username string
	Password string
	// From is an address, optionally with a name: "Nodus <no-reply@example.com>".
	From string
}

// Send gives up when ctx ends: net/smtp takes no context, so its deadline is set on the connection.
func (sender SMTPSender) Send(ctx context.Context, message Message) error {
	from, err := netmail.ParseAddress(sender.From)
	if err != nil {
		return fmt.Errorf("parse SMTP_FROM: %w", err)
	}

	var dialer net.Dialer
	connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(sender.Host, sender.Port))
	if err != nil {
		return fmt.Errorf("dial smtp: %w", err)
	}
	defer connection.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = connection.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(connection, sender.Host)
	if err != nil {
		return fmt.Errorf("smtp hello: %w", err)
	}
	defer client.Close()

	// The message holds one-time links: never send it in plaintext over the network.
	if ok, _ := client.Extension("STARTTLS"); ok {
		err = client.StartTLS(&tls.Config{ServerName: sender.Host})
		if err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	} else if !isLoopbackHost(sender.Host) {
		return fmt.Errorf("smtp server %s does not offer STARTTLS", sender.Host)
	}

	// PlainAuth refuses to send the password over a connection without TLS, except to localhost.
	if sender.Username != "" {
		err = client.Auth(smtp.PlainAuth("", sender.Username, sender.Password, sender.Host))
		if err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	err = client.Mail(from.Address)
	if err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}

	err = client.Rcpt(message.To)
	if err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	_, err = writer.Write(buildMessage(from, message, time.Now()))
	if err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}

	return client.Quit()
}

// isLoopbackHost: "localhost" or a loopback IP, so the message never leaves the machine.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

// headerValue drops line breaks, so a value can never add a header of its own.
var headerValue = strings.NewReplacer("\r", "", "\n", "")

// buildMessage is an RFC 5322 message: a UTF-8 subject and a quoted-printable plain-text body.
func buildMessage(from *netmail.Address, message Message, now time.Time) []byte {
	domain := from.Address[strings.LastIndex(from.Address, "@")+1:]

	var builder strings.Builder
	headers := [][2]string{
		{"From", from.String()},
		{"To", message.To},
		{"Subject", mime.QEncoding.Encode("utf-8", message.Subject)},
		{"Date", now.Format(time.RFC1123Z)},
		{"Message-ID", "<" + uuid.NewString() + "@" + domain + ">"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=UTF-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	}

	for _, header := range headers {
		builder.WriteString(header[0] + ": " + headerValue.Replace(header[1]) + "\r\n")
	}

	builder.WriteString("\r\n")

	// Writes to a strings.Builder never fail.
	body := quotedprintable.NewWriter(&builder)
	_, _ = body.Write([]byte(message.Text))
	_ = body.Close()

	return []byte(builder.String())
}
