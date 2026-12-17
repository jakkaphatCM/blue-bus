package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// errNoChargeGateway is PollOmise's answer when Omise is configured without
// a charge client.
var errNoChargeGateway = errors.New("omise poll: no charge gateway configured")

// PollOmise claims due Omise attempts (one short statement) and handles them
// one after another. Every Omise call is made with no transaction open;
// Settle opens its own after the call. A row whose handling fails stays
// claimed until its lease ends and is retried then.
func (u *paymentUsecase) PollOmise(ctx context.Context) (int, error) {
	if u.charges == nil {
		u.log.Error("omise poll skipped: no charge gateway configured")
		return 0, errNoChargeGateway
	}
	rows, err := u.payments.ClaimDueCallbacks(ctx, enums.PaymentGatewayOmise, u.now(), OmisePollLease, 0, CallbackBatch)
	if err != nil {
		return 0, err
	}
	settled := 0
	for i := range rows {
		if ctx.Err() != nil {
			return settled, ctx.Err()
		}
		done, err := u.pollOne(ctx, &rows[i])
		if err != nil {
			if ctx.Err() != nil {
				return settled, ctx.Err()
			}
			u.log.Error("omise poll: attempt not handled; retried after its lease",
				zap.String("payment", rows[i].PublicID), zap.Error(err))
			continue
		}
		if done {
			settled++
		}
	}
	return settled, nil
}

// pollOne handles one claimed attempt and reports whether it was settled.
func (u *paymentUsecase) pollOne(ctx context.Context, p *models.Payment) (bool, error) {
	log := u.log.With(zap.String("payment", p.PublicID))
	chargeID := ""
	if p.GatewayChargeID != nil {
		chargeID = *p.GatewayChargeID
	}
	if chargeID == "" {
		found, id, err := u.charges.FindCharge(ctx, p.PublicID)
		now := u.now()
		switch {
		case err != nil:
			// Omise unreachable says nothing about whether a charge exists.
			log.Warn("omise poll: charge search failed", zap.Error(err))
			return false, u.payments.Reschedule(ctx, p.ID, now.Add(omisePollDelay(p, now)))
		case found == nil && now.Sub(p.CreatedAt) < OmiseChargelessGiveUp:
			// Search lags behind charge creation: a miss this early proves nothing.
			return false, u.payments.Reschedule(ctx, p.ID, now.Add(OmisePollFast))
		case found == nil:
			log.Error("omise poll: no charge found for the attempt; failed as bank_unavailable")
			reason := enums.FailureBankUnavailable
			return u.settleAndDeliver(ctx, p.ID, GatewayResult{FailureReason: &reason})
		}
		adopted, err := u.payments.AdoptCharge(ctx, p.ID, id, now.Add(OmisePollFast))
		if err != nil {
			return false, err
		}
		if adopted {
			log.Info("omise poll: adopted the attempt's charge", zap.String("charge", id))
			chargeID = id
		} else {
			// The create request stored its charge (and 3-D Secure URI)
			// meanwhile: keep that and check the stored charge.
			cur, err := u.payments.FindByID(ctx, p.ID)
			if err != nil {
				return false, err
			}
			if cur.GatewayChargeID == nil {
				return false, errors.New("omise poll: charge not adopted and none stored")
			}
			chargeID = *cur.GatewayChargeID
		}
	}

	info, err := u.charges.RetrieveCharge(ctx, chargeID)
	now := u.now()
	if err != nil {
		log.Warn("omise poll: charge retrieval failed", zap.String("charge", chargeID), zap.Error(err))
		return false, u.payments.Reschedule(ctx, p.ID, now.Add(omisePollDelay(p, now)))
	}
	want, err := satangOf(p.Amount)
	if err != nil {
		return false, err
	}
	r, final := ResultFromCharge(info, want)
	if !final {
		return false, u.payments.Reschedule(ctx, p.ID, now.Add(omisePollDelay(p, now)))
	}
	return u.settleAndDeliver(ctx, p.ID, r)
}

// settleAndDeliver settles the attempt and marks its row delivered, so it is
// never claimed again. Settle is idempotent, so a crash between the two only
// settles again on the next claim.
func (u *paymentUsecase) settleAndDeliver(ctx context.Context, paymentID uint, r GatewayResult) (bool, error) {
	if _, err := u.Settle(ctx, paymentID, r); err != nil {
		return false, err
	}
	if err := u.payments.MarkCallbackDelivered(ctx, paymentID, u.now()); err != nil {
		return false, err
	}
	return true, nil
}

// omisePollDelay is how long a still-pending attempt waits for its next
// check: fast during the first OmisePollFastWindow after creation, slow after.
func omisePollDelay(p *models.Payment, now time.Time) time.Duration {
	if now.Sub(p.CreatedAt) < OmisePollFastWindow {
		return OmisePollFast
	}
	return OmisePollSlow
}
