package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// Email delivery limits: a claimed row is leased for EmailLease, at most
// EmailBatch rows are claimed per tick, one send may take EmailSendTimeout,
// and a row is given up after EmailMaxAttempts claims.
const (
	EmailLease       = 2 * time.Minute
	EmailBatch       = 20
	EmailSendTimeout = 15 * time.Second
	EmailMaxAttempts = 10
)

// EmailOutboxUsecase delivers queued emails.
type EmailOutboxUsecase interface {
	// DeliverDue claims due rows, renders each by kind from its frozen
	// payload, sends with no transaction open and marks it delivered, or
	// failed with a backoff. One failing row never blocks the others.
	DeliverDue(ctx context.Context) (delivered int, err error)
}

// EmailEnqueuer queues customer emails. Each call inserts one outbox row due
// now and joins the transaction in ctx. bookingPublicID builds the booking
// link stored in the payload (d.Link is overwritten).
type EmailEnqueuer interface {
	TripCancelled(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.TripCancelledData) error
	TripTimeChanged(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.TripTimeChangedData) error
}
