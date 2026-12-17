package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// CreatePayment locks only the users row: that serializes double submits and
// keeps "one pending attempt per order" race-free. The callback (or the
// gateway result) re-checks the order, its trips and seats under its own
// locks, so the checks here are early answers, not the final word. An Omise
// attempt is inserted and committed first; the card is charged after that,
// outside any transaction (design D4).
func (u *paymentUsecase) CreatePayment(ctx context.Context, in CreatePaymentInput) (*PaymentView, bool, error) {
	if fields := ValidatePaymentRequest(in, u.gateway); len(fields) > 0 {
		return nil, false, apperror.Validation(fields...)
	}
	isOmise := u.gateway == enums.PaymentGatewayOmise
	if isOmise && u.charges == nil {
		return nil, false, apperror.Internal(errors.New("payment: omise gateway has no charge client"))
	}

	var (
		view    *PaymentView
		created bool
		p       *models.Payment
		orderID string // the order's public ID
		satang  int64
	)
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, in.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		// Read the clock only once the users lock is held.
		now := u.now()
		o, err := u.orders.FindOwnedByPublicID(ctx, in.OrderPublicID, in.UserID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrOrderNotFound
		case err != nil:
			return apperror.Internal(err)
		}

		// A replay answers before the payable check: the order may have
		// changed since the first call.
		existing, err := u.payments.FindByIdempotencyKey(ctx, in.UserID, in.IdempotencyKey)
		switch {
		case err == nil:
			// The key belongs to this user; it must also belong to this order.
			if existing.OrderID != o.ID {
				return apperror.Validation(apperror.InvalidValue(idempotencyKeyField))
			}
			view = paymentViewOn(existing, o, now)
			return nil
		case !errors.Is(err, repository.ErrNotFound):
			return apperror.Internal(err)
		}

		if shown := o.StatusAt(now); shown != enums.OrderStatusPendingPayment {
			e := *apperror.ErrBookingNotPayable
			e.Fields = []apperror.FieldError{{
				Field: "orderId", Code: e.Code, Params: map[string]any{"status": string(shown)},
			}}
			return &e
		}

		bs, err := u.bookings.ListByOrder(ctx, o.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		items, err := u.itemsOf(ctx, bs)
		if err != nil {
			return apperror.Internal(err)
		}
		open, err := u.allLegsScheduled(ctx, items)
		if err != nil {
			return apperror.Internal(err)
		}
		if !open {
			return apperror.ErrTripNotBookable
		}

		if _, err := u.payments.FindPendingByOrder(ctx, o.ID); err == nil {
			return apperror.ErrPaymentInProgress
		} else if !errors.Is(err, repository.ErrNotFound) {
			return apperror.Internal(err)
		}

		p = &models.Payment{
			PublicID:       id.New(),
			OrderID:        o.ID,
			UserID:         in.UserID,
			IdempotencyKey: in.IdempotencyKey,
			Amount:         o.Total,
			Status:         enums.PaymentStatusPending,
			Gateway:        u.gateway,
		}
		if isOmise {
			// No charge yet: due now, so the poller resolves the attempt if
			// the charge call below never answers.
			if satang, err = satangOf(o.Total); err != nil {
				return apperror.Internal(err)
			}
			p.CallbackDueAt, p.CallbackNextAt = now, now
		} else {
			due := now.Add(u.callbackDelay)
			if in.LateCallback {
				due = o.ExpiresAt.Add(u.callbackDelay)
			}
			p.Outcome, p.FailureReason = &in.Outcome, in.FailureReason
			p.DuplicateCallback, p.LateCallback = in.DuplicateCallback, in.LateCallback
			p.CallbackDueAt, p.CallbackNextAt = due, due
		}
		if err := u.payments.Create(ctx, p); err != nil {
			return apperror.Internal(err)
		}
		view = paymentViewOn(p, o, now)
		orderID, created = o.PublicID, true
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, false, err
		}
		return nil, false, apperror.Internal(err)
	}
	if !created || !isOmise {
		return view, created, nil
	}
	v, err := u.chargeCard(ctx, p, orderID, in.CardToken, satang)
	if err != nil {
		return nil, false, err
	}
	return v, true, nil
}

// chargeCard charges the card for a committed Omise attempt, with no
// transaction open, and records what the gateway answered:
//   - a final charge (non-3DS card) is settled at once through Settle;
//   - a pending charge (3-D Secure) keeps the attempt pending with its
//     authorize URI, rechecked by the poller after OmisePollFast;
//   - a refusal (4xx) fails the attempt as card_declined with the code, or
//     as bank_unavailable when Omise rejected our key (401/403);
//   - anything else, a call cut off at OmiseCreateChargeTimeout included, is
//     ambiguous (a charge may exist): the attempt stays pending without a
//     charge id and the poller resolves it.
//
// The request's cancellation is ignored from here on: a charge in flight
// must be recorded even when the browser has gone.
func (u *paymentUsecase) chargeCard(ctx context.Context, p *models.Payment, orderPublicID, token string, satang int64) (*PaymentView, error) {
	ctx = context.WithoutCancel(ctx)
	log := u.log.With(zap.String("payment", p.PublicID))
	// Bounded so the request still answers inside the server's write
	// window; a call cut off here is ambiguous like any other timeout.
	cctx, cancel := context.WithTimeout(ctx, u.createChargeTimeout)
	info, chargeID, uri, err := u.charges.CreateCharge(cctx, ChargeRequest{
		AmountSatang: satang, Token: token, ReturnURI: u.clientURL + "/orders/" + orderPublicID,
		PaymentPublicID: p.PublicID, OrderPublicID: orderPublicID,
	})
	cancel()
	if err != nil {
		reason := enums.FailureCardDeclined
		code, definitive := u.charges.IsDefinitive(err)
		if st, authCode := gatewayAuthFailure(err); st != 0 {
			// Omise rejected our key, so nothing was charged; the card is
			// not at fault.
			logGatewayErr(log, "omise charge refused", err)
			code, definitive, reason = authCode, true, enums.FailureBankUnavailable
		}
		if !definitive {
			log.Warn("omise charge outcome unknown; the poller resolves it", zap.Error(err))
			return u.attemptView(ctx, p.ID, nil)
		}
		var codePtr *string
		if code != "" {
			codePtr = &code
		}
		if _, err := u.Settle(ctx, p.ID, GatewayResult{FailureReason: &reason, FailureCode: codePtr}); err != nil {
			log.Error("could not record a refused omise charge", zap.Error(err))
		}
		return u.attemptView(ctx, p.ID, nil)
	}

	if info.Status != "pending" {
		// Only a charge waiting for 3-D Secure has somewhere to send the
		// browser; Omise may answer a URI on a final charge too.
		uri = ""
	}
	if err := u.tx.InTx(ctx, func(ctx context.Context) error {
		return u.payments.SetCharge(ctx, p.ID, chargeID, uri, u.now().Add(OmisePollFast))
	}); err != nil {
		// The poller finds the charge by the attempt's public ID; the
		// browser still gets the authorize URI to finish 3-D Secure.
		log.Error("could not store the omise charge", zap.String("charge", chargeID), zap.Error(err))
		var fallback *string
		if uri != "" {
			fallback = &uri
		}
		return u.attemptView(ctx, p.ID, fallback)
	}
	if r, final := ResultFromCharge(info, satang); final {
		if _, err := u.Settle(ctx, p.ID, r); err != nil {
			log.Error("could not settle the omise charge; the poller retries", zap.String("charge", chargeID), zap.Error(err))
		}
	}
	return u.attemptView(ctx, p.ID, nil)
}

// attemptView reads the attempt and its order in one snapshot and builds the
// attempt's view now. authorizeURI, when set, stands in for a stored one the
// write of which failed.
func (u *paymentUsecase) attemptView(ctx context.Context, paymentID uint, authorizeURI *string) (*PaymentView, error) {
	var view *PaymentView
	err := u.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		p, err := u.payments.FindByID(ctx, paymentID)
		if err != nil {
			return err
		}
		o, err := u.orders.FindByID(ctx, p.OrderID)
		if err != nil {
			return err
		}
		if p.AuthorizeURI == nil {
			p.AuthorizeURI = authorizeURI
		}
		view = paymentViewOn(p, o, u.now())
		return nil
	})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return view, nil
}

// HandleCallback reads the attempt without a lock to reject unknown and
// mismatched payloads, then settles it in one transaction. A failure locks
// only the payment row. A success takes the seat lock order (users, hold,
// order, its bookings, payment, trip_seats) like the sweeper's order pass, so
// the two serialize and the deadline is judged once, under the locks, against
// a now read after them.
func (u *paymentUsecase) HandleCallback(ctx context.Context, cb PaymentCallback) (string, error) {
	p, err := u.payments.FindByPublicID(ctx, cb.PaymentID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return CallbackIgnored, nil
	case err != nil:
		return "", apperror.Internal(err)
	}
	if p.Outcome == nil || *p.Outcome != cb.Outcome || !sameReason(p.FailureReason, cb.FailureReason) {
		stored := "" // a gateway attempt has no simulator outcome
		if p.Outcome != nil {
			stored = string(*p.Outcome)
		}
		u.log.Warn("payment callback does not match the stored attempt",
			zap.String("payment", p.PublicID),
			zap.String("storedOutcome", stored), zap.String("callbackOutcome", string(cb.Outcome)))
		return CallbackIgnored, nil
	}

	return u.Settle(ctx, p.ID, GatewayResult{
		Succeeded:     *p.Outcome == enums.PaymentOutcomeSuccess,
		FailureReason: nil, // the simulator's stored reason is already on the row
	})
}

// Settle applies one final result to a pending attempt in one transaction.
// Both the simulator callback and gateway results come through here.
func (u *paymentUsecase) Settle(ctx context.Context, paymentID uint, r GatewayResult) (string, error) {
	p, err := u.payments.FindByID(ctx, paymentID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return CallbackIgnored, nil
	case err != nil:
		return "", apperror.Internal(err)
	}
	var status string
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		if r.Succeeded {
			status, err = u.settleSuccess(ctx, p, r)
		} else {
			status, err = u.settleFailure(ctx, p, r)
		}
		return err
	})
	if err != nil {
		return "", apperror.Internal(err)
	}
	return status, nil
}

// settleFailure marks a pending attempt failed. It touches no seats, so the
// payment row is its only lock.
func (u *paymentUsecase) settleFailure(ctx context.Context, p *models.Payment, r GatewayResult) (string, error) {
	lp, err := u.payments.FindByIDForUpdate(ctx, p.ID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return CallbackIgnored, nil
	case err != nil:
		return "", err
	}
	if lp.Status != enums.PaymentStatusPending {
		return string(lp.Status), nil
	}
	if r.FailureReason == nil && r.FailureCode == nil {
		// Simulator: the attempt already carries its failure_reason.
		if err := u.payments.Resolve(ctx, lp.ID, enums.PaymentStatusFailed, u.now()); err != nil {
			return "", err
		}
	} else if err := u.payments.ResolveFailed(ctx, lp.ID, r.FailureReason, r.FailureCode, u.now()); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusFailed), nil
}

// settleSuccess confirms every booking of the order or none (all or
// nothing). It ends the attempt refund_required when any booking cannot be
// confirmed: the order is past its deadline, cancelled or already paid, a
// trip is no longer scheduled, or a seat is no longer held by the order's
// hold. It ends refunded instead when the operator cancelled a trip of the
// order: the order or one of its bookings is cancelled with trip_cancelled,
// or a trip is cancelled and the trip cancel's pass has not reached the order
// yet. A missing user, hold or order means the order was deleted, and its
// payment with it (ON DELETE CASCADE), so the callback is ignored.
func (u *paymentUsecase) settleSuccess(ctx context.Context, p *models.Payment, r GatewayResult) (string, error) {
	// user_id and hold_id never change, so an unlocked read is enough to
	// know which rows to lock.
	ref, err := u.orders.FindByID(ctx, p.OrderID)
	if err != nil {
		return ignoreNotFound(err)
	}
	if _, err := u.users.FindByIDForUpdate(ctx, ref.UserID); err != nil {
		return ignoreNotFound(err)
	}
	if _, err := u.holds.FindByIDForUpdate(ctx, ref.HoldID); err != nil {
		return ignoreNotFound(err)
	}
	o, err := u.orders.FindByIDForUpdate(ctx, ref.ID)
	if err != nil {
		return ignoreNotFound(err)
	}
	bs, err := u.bookings.LockByOrder(ctx, o.ID)
	if err != nil {
		return "", err
	}
	lp, err := u.payments.FindByIDForUpdate(ctx, p.ID)
	if err != nil {
		return ignoreNotFound(err)
	}
	// Replays and the parallel duplicate land here.
	if lp.Status != enums.PaymentStatusPending {
		if lp.Status == enums.PaymentStatusFailed {
			// A charge that turned up after the poller gave up on it.
			if err := u.refundAfterGiveUp(ctx, lp, r, u.now()); err != nil {
				return "", err
			}
		}
		return string(lp.Status), nil
	}
	now := u.now()

	// A charge we cannot account for (amount or currency differs) goes back.
	if r.AmountMismatch {
		u.log.Warn("gateway charge does not match the attempt; refund required",
			zap.String("payment", lp.PublicID))
		return u.refundMismatch(ctx, lp, r, now)
	}

	// The operator cancelled a trip and the order, or a booking of it, with
	// it: the money goes straight back. Checked before any seat or status
	// write.
	if tripCancelled(o, bs) {
		return u.refundTripCancelled(ctx, lp, o, now)
	}

	if o.StatusAt(now) != enums.OrderStatusPendingPayment {
		// Past the deadline (written or not), cancelled, or already paid.
		if o.Status == enums.OrderStatusPendingPayment {
			// The sweeper has not run yet: expire it here, exactly as it would.
			if err := expireLockedOrder(ctx, u.seats, u.orders, u.bookings, o.HoldID, o.ID); err != nil {
				return "", err
			}
		}
		u.log.Info("payment arrived for an order that is no longer payable; refund required",
			zap.String("payment", lp.PublicID), zap.String("order", o.PublicID),
			zap.String("orderStatus", string(o.StatusAt(now))))
		return u.refund(ctx, lp, now)
	}

	locked, err := u.seats.LockByHold(ctx, o.HoldID)
	if err != nil {
		return "", err
	}
	items, err := u.itemsOf(ctx, bs)
	if err != nil {
		return "", err
	}
	// Checked under the seat lock, like CreateOrder.
	open, err := u.allLegsScheduled(ctx, items)
	if err != nil {
		return "", err
	}
	if !open {
		cancelled, err := u.anyLegCancelled(ctx, items)
		if err != nil {
			return "", err
		}
		if cancelled {
			// The trip cancel marked the trip and has not reached this order
			// yet; its pass cancels the order and frees the seats.
			return u.refundTripCancelled(ctx, lp, o, now)
		}
		// The customer is not told why yet (feature 21/23): log it loudly.
		u.log.Warn("payment arrived for an order with a trip not scheduled; refund required",
			zap.String("payment", lp.PublicID), zap.String("order", o.PublicID))
		return u.refund(ctx, lp, now)
	}
	if !heldForItems(locked, items, now) {
		// Settle safely instead of rolling back a callback the worker would
		// retry forever.
		u.log.Error("order's seats are no longer held by its hold; refund required",
			zap.String("payment", lp.PublicID), zap.String("order", o.PublicID),
			zap.Int("lockedSeats", len(locked)), zap.Int("items", len(items)))
		return u.refund(ctx, lp, now)
	}

	if _, err := u.seats.BookByHold(ctx, o.HoldID); err != nil {
		return "", err
	}
	if err := u.orders.MarkPaid(ctx, o.ID, now); err != nil {
		return "", err
	}
	if err := u.bookings.ConfirmByOrder(ctx, o.ID, now); err != nil {
		return "", err
	}
	if err := u.payments.Resolve(ctx, lp.ID, enums.PaymentStatusSucceeded, now); err != nil {
		return "", err
	}
	tickets := make([]models.Ticket, len(items))
	for i, it := range items {
		tickets[i] = models.Ticket{
			PublicID: id.New(), BookingID: it.BookingID, BookingItemID: it.ID, Status: enums.TicketStatusValid,
		}
	}
	if err := u.tickets.CreateMany(ctx, tickets); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusSucceeded), nil
}

// tripCancelled reports whether the operator's trip cancel already cancelled
// the order or any of its bookings.
func tripCancelled(o *models.Order, bs []models.Booking) bool {
	if o.Status == enums.OrderStatusCancelled && isTripCancelReason(o.CancellationReason) {
		return true
	}
	for i := range bs {
		if bs[i].Status == enums.BookingStatusCancelled && isTripCancelReason(bs[i].CancellationReason) {
			return true
		}
	}
	return false
}

func isTripCancelReason(r *enums.CancellationReason) bool {
	return r != nil && *r == enums.CancellationReasonTripCancelled
}

// itemsOf returns the items of every booking, booking by booking (each in
// Details' order).
func (u *paymentUsecase) itemsOf(ctx context.Context, bs []models.Booking) ([]models.BookingItem, error) {
	var items []models.BookingItem
	for i := range bs {
		_, its, err := u.bookings.Details(ctx, bs[i].ID)
		if err != nil {
			return nil, err
		}
		items = append(items, its...)
	}
	return items, nil
}

func (u *paymentUsecase) refund(ctx context.Context, p *models.Payment, now time.Time) (string, error) {
	if err := u.payments.Resolve(ctx, p.ID, enums.PaymentStatusRefundRequired, now); err != nil {
		return "", err
	}
	if err := enqueueGatewayRefund(ctx, u.refunds, p, p.Amount, nil, now); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusRefundRequired), nil
}

// refundMismatch ends a success whose charge does not match the attempt
// refund_required and refunds what the gateway actually charged.
func (u *paymentUsecase) refundMismatch(ctx context.Context, p *models.Payment, r GatewayResult, now time.Time) (string, error) {
	if err := u.payments.Resolve(ctx, p.ID, enums.PaymentStatusRefundRequired, now); err != nil {
		return "", err
	}
	if err := u.refundCharged(ctx, p, r, now); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusRefundRequired), nil
}

// refundAfterGiveUp handles a gateway success that reaches an attempt
// already failed: the poller gave up on it as chargeless (no charge found
// within OmiseChargelessGiveUp), and the charge turned up after all, through
// the create call's late answer or a poll that was still searching. Money was
// taken for nothing booked, so a whole-attempt refund of the charged amount
// is queued, once (a repeat finds the job); the attempt keeps its status. The
// caller holds the payment row lock.
func (u *paymentUsecase) refundAfterGiveUp(ctx context.Context, p *models.Payment, r GatewayResult, now time.Time) error {
	if p.Gateway != enums.PaymentGatewayOmise || p.GatewayChargeID == nil {
		return nil
	}
	if u.refunds == nil {
		return errors.New("refund outbox is not configured")
	}
	jobs, err := u.refunds.ListByPayments(ctx, []uint{p.ID})
	if err != nil {
		return err
	}
	for i := range jobs {
		if jobs[i].BookingRefundID == nil {
			return nil // already queued
		}
	}
	u.log.Warn("gateway charge succeeded after the attempt failed; refunding it",
		zap.String("payment", p.PublicID), zap.String("charge", *p.GatewayChargeID))
	return u.refundCharged(ctx, p, r, now)
}

// refundCharged queues a whole-attempt refund of what the gateway actually
// charged (ChargeSatang in ChargeCurrency), in the caller's transaction. A
// charge in another currency than THB is not refunded automatically: it is
// logged for a manual refund. A payment without a gateway charge
// (simulator) needs nothing.
func (u *paymentUsecase) refundCharged(ctx context.Context, p *models.Payment, r GatewayResult, now time.Time) error {
	if p.Gateway != enums.PaymentGatewayOmise || p.GatewayChargeID == nil {
		return nil
	}
	if !isTHB(r.ChargeCurrency) || r.ChargeSatang <= 0 {
		u.log.Error("gateway charge cannot be refunded automatically; refund it by hand",
			zap.String("payment", p.PublicID), zap.String("charge", *p.GatewayChargeID),
			zap.String("currency", r.ChargeCurrency), zap.Int64("amount", r.ChargeSatang))
		return nil
	}
	return enqueueGatewayRefund(ctx, u.refunds, p, decimal.New(r.ChargeSatang, -2), nil, now)
}

// refundTripCancelled ends a success on an order whose trip the operator
// cancelled: refunded at once, not refund_required (an Omise charge goes back
// through the refund outbox).
func (u *paymentUsecase) refundTripCancelled(ctx context.Context, p *models.Payment, o *models.Order, now time.Time) (string, error) {
	u.log.Info("payment arrived for an order whose trip was cancelled; refunded",
		zap.String("payment", p.PublicID), zap.String("order", o.PublicID))
	if err := u.payments.Resolve(ctx, p.ID, enums.PaymentStatusRefunded, now); err != nil {
		return "", err
	}
	if err := enqueueGatewayRefund(ctx, u.refunds, p, p.Amount, nil, now); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusRefunded), nil
}

// anyLegCancelled reports whether any trip of the items is cancelled.
func (u *paymentUsecase) anyLegCancelled(ctx context.Context, items []models.BookingItem) (bool, error) {
	checked := map[uint]struct{}{}
	for _, it := range items {
		if _, ok := checked[it.TripID]; ok {
			continue
		}
		checked[it.TripID] = struct{}{}
		cancelled, err := u.trips.IsCancelled(ctx, it.TripID)
		if err != nil || cancelled {
			return cancelled, err
		}
	}
	return false, nil
}

// allLegsScheduled reports whether every trip of the items is still scheduled.
func (u *paymentUsecase) allLegsScheduled(ctx context.Context, items []models.BookingItem) (bool, error) {
	checked := map[uint]struct{}{}
	for _, it := range items {
		if _, ok := checked[it.TripID]; ok {
			continue
		}
		checked[it.TripID] = struct{}{}
		open, err := u.trips.IsStillScheduled(ctx, it.TripID)
		if err != nil || !open {
			return false, err
		}
	}
	return true, nil
}

// heldForItems reports whether the hold's locked seats are exactly the
// items' seats and every one is still held at now (held_until > now). No
// items is never held.
func heldForItems(locked []models.TripSeat, items []models.BookingItem, now time.Time) bool {
	if len(items) == 0 || len(locked) != len(items) {
		return false
	}
	want := make(map[uint]struct{}, len(items))
	for _, it := range items {
		want[it.TripSeatID] = struct{}{}
	}
	for _, s := range locked {
		if _, ok := want[s.ID]; !ok || s.StateAt(now) != enums.SeatStateHeld {
			return false
		}
	}
	return true
}

func sameReason(a, b *enums.PaymentFailureReason) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ignoreNotFound maps a deleted row to CallbackIgnored.
func ignoreNotFound(err error) (string, error) {
	if errors.Is(err, repository.ErrNotFound) {
		return CallbackIgnored, nil
	}
	return "", err
}

func (u *paymentUsecase) ClaimDueCallbacks(ctx context.Context) ([]CallbackJob, error) {
	rows, err := u.payments.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, u.now(), CallbackLease, CallbackMaxAttempts, CallbackBatch)
	if err != nil {
		return nil, err
	}
	jobs := make([]CallbackJob, 0, len(rows))
	for _, p := range rows {
		jobs = append(jobs, CallbackJob{
			PaymentID: p.ID, Attempt: p.CallbackAttempts, Duplicate: p.DuplicateCallback,
			Body: PaymentCallback{PaymentID: p.PublicID, Outcome: *p.Outcome, FailureReason: p.FailureReason},
		})
	}
	return jobs, nil
}

func (u *paymentUsecase) MarkCallbackDelivered(ctx context.Context, paymentID uint) error {
	return u.payments.MarkCallbackDelivered(ctx, paymentID, u.now())
}
