package usecase

import (
	"context"
	"errors"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// Refund outbox limits (design D8): at most RefundBatch jobs are claimed per
// tick and run one after another, each gateway call bounded by
// RefundCallTimeout (RefundCallsPerJob at most: list, create, and on the
// last attempt one more list). RefundLease must exceed
// RefundBatch*RefundCallsPerJob*RefundCallTimeout so a claimed job stays
// leased until the whole batch is done. A job that fails RefundMaxAttempts
// times ends failed.
const (
	RefundCallsPerJob = 3
	RefundLease       = 3 * time.Minute
	RefundBatch       = 5
	RefundMaxAttempts = 10
	RefundCallTimeout = 10 * time.Second
	RefundPoll        = 5 * time.Second
)

// RefundBackoff is the wait before retry after the attempts-th failed try,
// indexed by min(attempts-1, len-1): the last step repeats.
var RefundBackoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

// refundMetaKey is the metadata key that ties a gateway refund to its job,
// so a job retried after a crash adopts the refund it already made.
const refundMetaKey = "payment_refund_id"

// GatewayRefund is the part of a gateway refund the outbox needs.
type GatewayRefund struct {
	ID       string
	Metadata map[string]string
}

// RefundGateway moves money back on a gateway charge.
type RefundGateway interface {
	ListRefunds(ctx context.Context, chargeID string) ([]GatewayRefund, error)
	CreateRefund(ctx context.Context, chargeID string, satang int64, meta map[string]string) (string, error)
}

// PaymentRefundUsecase drains the payment_refunds outbox.
type PaymentRefundUsecase interface {
	// Enabled reports whether a refund gateway is configured.
	Enabled() bool
	// RunDue claims due jobs and refunds each through the gateway with no
	// transaction open. It returns how many jobs succeeded.
	RunDue(ctx context.Context) (done int, err error)
}

type paymentRefundUsecase struct {
	repo    repository.PaymentRefundRepository
	gateway RefundGateway
	clock   clock.Clock
	log     *zap.Logger
}

// NewPaymentRefundUsecase builds the refund outbox usecase. A nil gateway
// leaves it disabled.
func NewPaymentRefundUsecase(r repository.PaymentRefundRepository, gw RefundGateway, c clock.Clock, log *zap.Logger) PaymentRefundUsecase {
	return &paymentRefundUsecase{repo: r, gateway: gw, clock: c, log: log.Named("payment-refund")}
}

func (u *paymentRefundUsecase) Enabled() bool { return u.gateway != nil }

// enqueueGatewayRefund queues a refund of amount on p's gateway charge, in
// the caller's transaction, right after the refund decision. It is a no-op
// for a payment without a gateway charge (simulator). It takes no lock.
func enqueueGatewayRefund(ctx context.Context, repo repository.PaymentRefundRepository, p *models.Payment, amount decimal.Decimal, bookingRefundID *uint, now time.Time) error {
	if p.Gateway != enums.PaymentGatewayOmise || p.GatewayChargeID == nil {
		return nil
	}
	if repo == nil {
		return errors.New("refund outbox is not configured")
	}
	return repo.Enqueue(ctx, &models.PaymentRefund{
		PublicID: id.New(), PaymentID: p.ID, BookingRefundID: bookingRefundID, Amount: amount,
		Status: enums.RefundJobPending, NextAt: now, CreatedAt: now, UpdatedAt: now,
	})
}

func (u *paymentRefundUsecase) RunDue(ctx context.Context) (int, error) {
	if u.gateway == nil {
		return 0, nil
	}
	jobs, err := u.repo.ClaimDue(ctx, u.clock(), RefundLease, RefundBatch)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, job := range jobs {
		if ctx.Err() != nil {
			return done, nil
		}
		if job.LeasedUntil == nil { // ClaimDue always sets it
			continue
		}
		lease := *job.LeasedUntil
		refundID, err := u.refund(ctx, job)
		if err != nil && ctx.Err() == nil && job.Attempts >= RefundMaxAttempts {
			// Before giving up: a create that timed out may have made the
			// refund all the same, and a failed job is refunded by hand.
			if id, found, lerr := u.findMade(ctx, job); lerr == nil && found {
				u.log.Warn("gateway refund made despite an error; adopted",
					zap.String("refund", job.PublicID), zap.Error(err))
				refundID, err = id, nil
			}
		}
		if err != nil {
			if ctx.Err() != nil {
				return done, nil
			}
			u.retry(ctx, job, lease, err)
			continue
		}
		if err := u.repo.MarkSucceeded(ctx, job.ID, lease, refundID, u.clock()); err != nil {
			if ctx.Err() == nil {
				u.log.Error("mark refund succeeded", zap.String("refund", job.PublicID), zap.Error(err))
			}
			continue
		}
		done++
	}
	return done, nil
}

// refund adopts a gateway refund already made for job, or makes one.
func (u *paymentRefundUsecase) refund(ctx context.Context, job repository.ClaimedRefund) (string, error) {
	if job.ChargeID == "" {
		return "", errors.New("payment has no gateway charge")
	}
	if id, found, err := u.findMade(ctx, job); err != nil || found {
		return id, err
	}
	satang, err := satangOf(job.Amount)
	if err != nil {
		return "", err
	}
	meta := map[string]string{refundMetaKey: job.PublicID}
	if job.BookingRefundID != nil {
		meta["booking_refund_id"] = strconv.FormatUint(uint64(*job.BookingRefundID), 10)
	}
	cctx, cancel := context.WithTimeout(ctx, RefundCallTimeout)
	defer cancel()
	return u.gateway.CreateRefund(cctx, job.ChargeID, satang, meta)
}

// findMade looks up the gateway refund already made for job, by its
// metadata.
func (u *paymentRefundUsecase) findMade(ctx context.Context, job repository.ClaimedRefund) (string, bool, error) {
	if job.ChargeID == "" {
		return "", false, nil
	}
	lctx, cancel := context.WithTimeout(ctx, RefundCallTimeout)
	defer cancel()
	existing, err := u.gateway.ListRefunds(lctx, job.ChargeID)
	if err != nil {
		return "", false, err
	}
	for _, r := range existing {
		if r.Metadata[refundMetaKey] == job.PublicID {
			return r.ID, true, nil
		}
	}
	return "", false, nil
}

// retry backs the job off, or ends it failed at RefundMaxAttempts.
func (u *paymentRefundUsecase) retry(ctx context.Context, job repository.ClaimedRefund, lease time.Time, cause error) {
	failed := job.Attempts >= RefundMaxAttempts
	fields := []zap.Field{zap.String("refund", job.PublicID), zap.Int("attempt", job.Attempts), zap.Error(cause)}
	if failed {
		u.log.Error("gateway refund failed for good", fields...)
	} else {
		u.log.Warn("gateway refund failed", fields...)
	}
	idx := max(min(job.Attempts-1, len(RefundBackoff)-1), 0)
	next := u.clock().Add(RefundBackoff[idx])
	if err := u.repo.Retry(ctx, job.ID, lease, next, job.Attempts, refundErrText(cause), failed); err != nil && ctx.Err() == nil {
		u.log.Error("reschedule refund", zap.String("refund", job.PublicID), zap.Error(err))
	}
}

// refundErrText is a short, key-free description of a failed refund: the
// error text, capped. Gateway errors carry only a status and a code.
func refundErrText(err error) string {
	return truncateUTF8(err.Error(), 200)
}

// truncateUTF8 cuts s to at most n bytes without splitting a rune.
func truncateUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
