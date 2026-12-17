package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// CreatePaymentInput is one request to start a payment attempt. With the
// simulator, Outcome, FailureReason and the two flags script what it will
// report back; with Omise, CardToken is the one-time card token from Omise.js.
type CreatePaymentInput struct {
	UserID            uint
	OrderPublicID     string
	IdempotencyKey    string
	Outcome           enums.PaymentOutcome
	FailureReason     *enums.PaymentFailureReason
	DuplicateCallback bool
	LateCallback      bool
	CardToken         string
}

// PaymentView is a payment attempt as its owner sees it. Status is the shown
// status on its order (models.Payment.ShownStatusOn).
type PaymentView struct {
	PublicID      string
	Status        enums.PaymentStatus
	Amount        decimal.Decimal
	FailureReason *enums.PaymentFailureReason
	CreatedAt     time.Time
	ResolvedAt    *time.Time
	// AuthorizeURI is where the browser completes 3-D Secure, set while a
	// gateway attempt waits for it; nil otherwise.
	AuthorizeURI *string
}

// PaymentCallback is the simulated gateway's signed callback body.
type PaymentCallback struct {
	PaymentID     string                      `json:"paymentId"`
	Outcome       enums.PaymentOutcome        `json:"outcome"`
	FailureReason *enums.PaymentFailureReason `json:"failureReason,omitempty"`
}

// CallbackIgnored is HandleCallback's status for an unknown payment or a
// payload that does not match the stored attempt.
const CallbackIgnored = "ignored"

// Callback delivery limits: a claimed row is leased for CallbackLease, at
// most CallbackBatch rows are claimed per tick and delivered one after
// another, each POST bounded by CallbackSendTimeout, and a row is given up
// after CallbackMaxAttempts claims. The lease is also the retry delay after
// a failed delivery (callback_next_at = claim + lease), so it stays short and
// the batch is sized to fit inside it: CallbackLease must exceed
// CallbackBatch*CallbackSendTimeout (25s), pinned by
// TestCallbackLease_CoversFullBatch.
const (
	CallbackLease       = 30 * time.Second
	CallbackBatch       = 5
	CallbackSendTimeout = 5 * time.Second
	CallbackMaxAttempts = 10
)

// Omise poll cadence (design D6). A pending charge is checked again after
// OmisePollFast for the first OmisePollFastWindow after the attempt was
// created, then after OmisePollSlow; it is never given up, because Omise
// expires an unauthorized charge itself. An attempt with no charge id still
// has none found OmiseChargelessGiveUp after creation fails bank_unavailable
// (Omise search lags a few seconds, so an earlier miss proves nothing).
const (
	OmisePollFast         = 3 * time.Second
	OmisePollSlow         = 60 * time.Second
	OmisePollFastWindow   = 15 * time.Minute
	OmiseChargelessGiveUp = 2 * time.Minute
)

// OmiseCreateChargeTimeout bounds the create-charge call. POST
// /orders/:id/payments runs a transaction, this call, a second transaction,
// Settle and a snapshot read inside the server's 10s WriteTimeout
// (engine.ServerConfig), so the call gives up well before it: a charge
// still unanswered then is ambiguous and the poller resolves it.
const OmiseCreateChargeTimeout = 6 * time.Second

// OmisePollLease is how long a poll claim keeps its rows. A claimed row costs
// up to two Omise calls (search, retrieve), each bounded by the client's
// omise.DefaultTimeout, and the batch runs one row after another, so the
// lease must exceed CallbackBatch*2*omise.DefaultTimeout (100s), pinned by
// TestOmisePollLease_CoversFullBatch; otherwise another instance re-claims a
// row still being handled. It is also the retry delay of a row whose
// handling failed.
const OmisePollLease = 2 * time.Minute

// ChargeRequest is one card charge for a payment attempt. The payment public
// ID is the charge's description and idempotency reference.
type ChargeRequest struct {
	AmountSatang    int64
	Token           string
	ReturnURI       string
	PaymentPublicID string
	OrderPublicID   string
}

// ChargeGateway charges cards at the payment gateway (Omise). It is never
// called inside a transaction.
type ChargeGateway interface {
	// CreateCharge returns the charge, its ID and its 3-D Secure authorize
	// URI ("" when none).
	CreateCharge(ctx context.Context, req ChargeRequest) (ChargeInfo, string, string, error)
	RetrieveCharge(ctx context.Context, chargeID string) (ChargeInfo, error)
	// FindCharge finds the charge made for a payment attempt, or nil when
	// there is none (yet).
	FindCharge(ctx context.Context, paymentPublicID string) (*ChargeInfo, string, error)
	// IsDefinitive reports whether err means the gateway refused the request
	// (nothing was charged), with the gateway's error code.
	IsDefinitive(err error) (code string, ok bool)
}

// CallbackJob is one claimed callback to deliver. Attempt counts this claim
// (1 on the first try). Duplicate asks for the same signed request twice.
type CallbackJob struct {
	PaymentID uint
	Attempt   int
	Duplicate bool
	Body      PaymentCallback
}

// PaymentUsecase runs the simulated payment flow.
type PaymentUsecase interface {
	// CreatePayment records a pending attempt on the caller's order, for the
	// order's total. A simulator attempt is settled by the simulated
	// callback; an Omise attempt charges the card after the insert commits
	// and settles a final charge at once. A repeated Idempotency-Key returns
	// the existing attempt with created=false, whatever the order's state is
	// now, before any gateway call. It does not touch holds or seats.
	CreatePayment(ctx context.Context, in CreatePaymentInput) (view *PaymentView, created bool, err error)
	// HandleCallback applies a verified callback idempotently and returns the
	// payment's stored status after processing, or CallbackIgnored. A success
	// confirms every booking of the order or none: when the order is still
	// live, every trip still scheduled and every seat still held by its hold,
	// it marks the order paid, confirms all its bookings, books their seats
	// and issues their tickets in one transaction. Otherwise the payment
	// becomes refund_required (refunded when a trip of the order was
	// cancelled). A payment that is no longer pending is returned unchanged.
	HandleCallback(ctx context.Context, cb PaymentCallback) (status string, err error)
	// Settle applies one final result (simulator or gateway) to a pending
	// attempt in one transaction and returns the stored status. A gateway
	// success on an Omise attempt that already failed (the poller gave up
	// on it as chargeless) queues one whole-attempt refund of the charged
	// amount and keeps the failed status.
	Settle(ctx context.Context, paymentID uint, r GatewayResult) (status string, err error)
	// ClaimDueCallbacks leases the due, undelivered callbacks in one short
	// statement; delivery happens outside any transaction.
	ClaimDueCallbacks(ctx context.Context) ([]CallbackJob, error)
	// MarkCallbackDelivered records a 2xx delivery.
	MarkCallbackDelivered(ctx context.Context, paymentID uint) error
	// PollOmise claims up to CallbackBatch due pending Omise attempts and
	// reads each one's charge from Omise, with no transaction open: a final
	// charge is settled and the row marked delivered, anything else is
	// rescheduled (design D6). It returns how many attempts it settled.
	PollOmise(ctx context.Context) (settled int, err error)
}

// PaymentDeps are the payment usecase's dependencies.
type PaymentDeps struct {
	Tx       TxRunner
	Users    repository.UserRepository
	Trips    repository.TripRepository
	Seats    repository.TripSeatRepository
	Holds    repository.HoldRepository
	Orders   repository.OrderRepository
	Bookings repository.BookingRepository
	Payments repository.PaymentRepository
	Tickets  repository.TicketRepository
	// PaymentRefunds is the gateway refund outbox; needed only for gateway
	// payments (a refund of an Omise charge without it is an error).
	PaymentRefunds repository.PaymentRefundRepository
	Clock          clock.Clock
	CallbackDelay  time.Duration
	// Gateway is the configured gateway; empty means the simulator.
	Gateway enums.PaymentGateway
	// Charges is the card gateway, needed only when Gateway is omise.
	Charges ChargeGateway
	// ClientURL is the customer app's origin, for the 3-D Secure return URI.
	ClientURL string
	// Log records ignored callbacks and refunds; nil means no logging.
	Log *zap.Logger
}

type paymentUsecase struct {
	tx            TxRunner
	users         repository.UserRepository
	trips         repository.TripRepository
	seats         repository.TripSeatRepository
	holds         repository.HoldRepository
	orders        repository.OrderRepository
	bookings      repository.BookingRepository
	payments      repository.PaymentRepository
	tickets       repository.TicketRepository
	refunds       repository.PaymentRefundRepository
	now           clock.Clock
	callbackDelay time.Duration
	gateway       enums.PaymentGateway
	charges       ChargeGateway
	clientURL     string
	log           *zap.Logger
	// createChargeTimeout is OmiseCreateChargeTimeout (tests shorten it).
	createChargeTimeout time.Duration
}

// NewPaymentUsecase builds the PaymentUsecase.
func NewPaymentUsecase(d PaymentDeps) PaymentUsecase {
	log := d.Log
	if log == nil {
		log = zap.NewNop()
	}
	gw := d.Gateway
	if gw == "" {
		gw = enums.PaymentGatewaySimulator
	}
	return &paymentUsecase{
		tx: d.Tx, users: d.Users, trips: d.Trips, seats: d.Seats, holds: d.Holds,
		orders: d.Orders, bookings: d.Bookings, payments: d.Payments, tickets: d.Tickets, refunds: d.PaymentRefunds,
		now: d.Clock, callbackDelay: d.CallbackDelay, log: log,
		gateway: gw, charges: d.Charges, clientURL: strings.TrimRight(d.ClientURL, "/"),
		createChargeTimeout: OmiseCreateChargeTimeout,
	}
}
