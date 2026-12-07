// Package mailer sends transactional email.
package mailer

import "context"

// Message is one plain-text email.
type Message struct {
	To, Subject, Body string
}

// Mailer sends the emails the API needs.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, name, link string) error
	// Send delivers m. It fails on CR/LF in To or Subject.
	Send(ctx context.Context, m Message) error
}
