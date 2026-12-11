package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

type emailOutboxUsecase struct {
	repo   repository.EmailOutboxRepository
	mailer mailer.Mailer
	clock  clock.Clock
	log    *zap.Logger
}

// NewEmailOutboxUsecase returns the outbox delivery usecase.
func NewEmailOutboxUsecase(r repository.EmailOutboxRepository, m mailer.Mailer, c clock.Clock, log *zap.Logger) EmailOutboxUsecase {
	return &emailOutboxUsecase{repo: r, mailer: m, clock: c, log: log.Named("email-outbox")}
}

// emailBackoff is the wait before retry after the attempts-th failed try.
func emailBackoff(attempts int) time.Duration {
	switch {
	case attempts <= 1:
		return time.Minute
	case attempts == 2:
		return 5 * time.Minute
	case attempts == 3:
		return 15 * time.Minute
	default:
		return time.Hour
	}
}

func (u *emailOutboxUsecase) DeliverDue(ctx context.Context) (int, error) {
	rows, err := u.repo.ClaimDue(ctx, u.clock(), EmailLease, EmailMaxAttempts, EmailBatch)
	if err != nil {
		return 0, err
	}
	delivered := 0
	for _, row := range rows {
		if ctx.Err() != nil {
			return delivered, nil
		}
		if err := u.send(ctx, row); err != nil {
			if ctx.Err() != nil {
				return delivered, nil
			}
			fields := []zap.Field{zap.String("emailId", row.PublicID), zap.String("kind", string(row.Kind)), zap.Int("attempt", row.Attempts), zap.Error(err)}
			if row.Attempts >= EmailMaxAttempts {
				u.log.Error("email given up", fields...)
			} else {
				u.log.Warn("email send failed", fields...)
			}
			if merr := u.repo.MarkFailed(ctx, row.ID, err.Error(), u.clock().Add(emailBackoff(row.Attempts))); merr != nil && ctx.Err() == nil {
				u.log.Error("mark email failed", zap.String("emailId", row.PublicID), zap.Error(merr))
			}
			continue
		}
		if err := u.repo.MarkDelivered(ctx, row.ID, u.clock()); err != nil {
			if ctx.Err() == nil {
				u.log.Error("mark email delivered", zap.String("emailId", row.PublicID), zap.Error(err))
			}
			continue
		}
		delivered++
	}
	return delivered, nil
}

func (u *emailOutboxUsecase) send(ctx context.Context, row models.EmailOutbox) error {
	msg, err := renderEmail(row)
	if err != nil {
		return err
	}
	sctx, cancel := context.WithTimeout(ctx, EmailSendTimeout)
	defer cancel()
	return u.mailer.Send(sctx, msg)
}

func renderEmail(row models.EmailOutbox) (mailer.Message, error) {
	var msg mailer.Message
	switch row.Kind {
	case enums.EmailKindTripCancelled:
		var d mailer.TripCancelledData
		if err := json.Unmarshal(row.Payload, &d); err != nil {
			return msg, fmt.Errorf("decode payload: %w", err)
		}
		msg = mailer.RenderTripCancelled(d)
	case enums.EmailKindTripTimeChanged:
		var d mailer.TripTimeChangedData
		if err := json.Unmarshal(row.Payload, &d); err != nil {
			return msg, fmt.Errorf("decode payload: %w", err)
		}
		msg = mailer.RenderTripTimeChanged(d)
	case enums.EmailKindBookingCancelledByAdmin:
		var d mailer.BookingCancelledByAdminData
		if err := json.Unmarshal(row.Payload, &d); err != nil {
			return msg, fmt.Errorf("decode payload: %w", err)
		}
		msg = mailer.RenderBookingCancelledByAdmin(d)
	default:
		return msg, fmt.Errorf("unknown email kind %q", row.Kind)
	}
	msg.To = row.ToEmail
	return msg, nil
}

type emailEnqueuer struct {
	repo      repository.EmailOutboxRepository
	clock     clock.Clock
	clientURL string
}

// NewEmailEnqueuer returns the enqueuer that writes outbox rows.
func NewEmailEnqueuer(r repository.EmailOutboxRepository, c clock.Clock, cfg *config.Config) EmailEnqueuer {
	return &emailEnqueuer{repo: r, clock: c, clientURL: strings.TrimRight(cfg.ClientURL, "/")}
}

func (e *emailEnqueuer) link(bookingPublicID string) string {
	return e.clientURL + "/bookings/" + bookingPublicID
}

func (e *emailEnqueuer) enqueue(ctx context.Context, kind enums.EmailKind, bookingID uint, to string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return e.repo.Enqueue(ctx, []models.EmailOutbox{{
		Kind: kind, ToEmail: to, BookingID: &bookingID, Payload: raw, NextAt: e.clock(),
	}})
}

func (e *emailEnqueuer) TripCancelled(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.TripCancelledData) error {
	d.Link = e.link(bookingPublicID)
	return e.enqueue(ctx, enums.EmailKindTripCancelled, bookingID, to, d)
}

func (e *emailEnqueuer) TripTimeChanged(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.TripTimeChangedData) error {
	d.Link = e.link(bookingPublicID)
	return e.enqueue(ctx, enums.EmailKindTripTimeChanged, bookingID, to, d)
}

func (e *emailEnqueuer) BookingCancelledByAdmin(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.BookingCancelledByAdminData) error {
	d.Link = e.link(bookingPublicID)
	return e.enqueue(ctx, enums.EmailKindBookingCancelledByAdmin, bookingID, to, d)
}
