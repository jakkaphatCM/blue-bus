package mailer

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
)

type smtpMailer struct {
	addr string
	from string
}

// NewSMTPMailer sends through an unauthenticated SMTP server (Mailpit in dev).
func NewSMTPMailer(cfg *config.Config) Mailer {
	return &smtpMailer{addr: net.JoinHostPort(cfg.SMTPHost, cfg.SMTPPort), from: cfg.MailFrom}
}

func (m *smtpMailer) SendPasswordReset(ctx context.Context, to, name, link string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	msg, err := buildResetMessage(m.from, to, name, link)
	if err != nil {
		return err
	}
	sender, err := mail.ParseAddress(m.from)
	if err != nil {
		return fmt.Errorf("parse MAIL_FROM: %w", err)
	}
	if err := smtp.SendMail(m.addr, nil, sender.Address, []string{to}, msg); err != nil {
		return fmt.Errorf("send reset mail: %w", err)
	}
	return nil
}

func hasCRLF(s string) bool { return strings.ContainsAny(s, "\r\n") }

// buildResetMessage assembles the RFC 5322 message. It rejects CR/LF in the
// recipient and name to prevent header injection.
func buildResetMessage(from, to, name, link string) ([]byte, error) {
	if hasCRLF(to) || hasCRLF(name) || hasCRLF(from) {
		return nil, errors.New("mailer: CR/LF not allowed in header fields")
	}
	if _, err := mail.ParseAddress(to); err != nil {
		return nil, fmt.Errorf("mailer: invalid recipient: %w", err)
	}
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("mailer: invalid sender: %w", err)
	}
	headers := []string{
		"From: " + sender.String(), // Address.String Q-encodes non-ASCII names
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("utf-8", resetSubject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
	}
	body := strings.ReplaceAll(resetBody(name, link), "\n", "\r\n")
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + body), nil
}
