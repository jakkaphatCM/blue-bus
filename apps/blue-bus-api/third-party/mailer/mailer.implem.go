package mailer

import (
	"context"
	"crypto/tls"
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
	if hasCRLF(name) {
		return errors.New("mailer: CR/LF not allowed in header fields")
	}
	return m.Send(ctx, Message{To: to, Subject: resetSubject, Body: resetBody(name, link)})
}

// Send delivers one plain-text message. It rejects CR/LF in the recipient and
// subject (header injection) and honours ctx for the whole exchange.
func (m *smtpMailer) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := buildMessage(m.from, msg.To, msg.Subject, msg.Body)
	if err != nil {
		return err
	}
	sender, err := mail.ParseAddress(m.from)
	if err != nil {
		return fmt.Errorf("parse MAIL_FROM: %w", err)
	}
	if err := sendMail(ctx, m.addr, sender.Address, msg.To, raw); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}

// sendMail is smtp.SendMail (no auth, STARTTLS when offered) bounded by ctx:
// the dial honours ctx, and its deadline applies to every read and write, so
// a server that stops answering cannot hold the caller past it.
func sendMail(ctx context.Context, addr, from, to string, msg []byte) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
	}
	// Unblock a pending read or write if ctx is cancelled without a deadline.
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()

	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Hello("localhost"); err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func hasCRLF(s string) bool { return strings.ContainsAny(s, "\r\n") }

// buildResetMessage assembles the password reset message. It rejects CR/LF
// in the recipient and name to prevent header injection.
func buildResetMessage(from, to, name, link string) ([]byte, error) {
	if hasCRLF(name) {
		return nil, errors.New("mailer: CR/LF not allowed in header fields")
	}
	return buildMessage(from, to, resetSubject, resetBody(name, link))
}

// buildMessage assembles the RFC 5322 message. It rejects CR/LF in the
// recipient, sender and subject to prevent header injection.
func buildMessage(from, to, subject, body string) ([]byte, error) {
	if hasCRLF(to) || hasCRLF(subject) || hasCRLF(from) {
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
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + strings.ReplaceAll(body, "\n", "\r\n")), nil
}
