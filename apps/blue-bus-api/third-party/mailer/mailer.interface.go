// Package mailer sends transactional email.
package mailer

import "context"

// Mailer sends the emails the auth module needs.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, name, link string) error
}
