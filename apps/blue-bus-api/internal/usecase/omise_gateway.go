package usecase

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/omise"
)

// omiseGateway adapts the Omise client to ChargeGateway.
type omiseGateway struct {
	c *omise.Client
}

// NewOmiseGateway wraps an Omise client as the card gateway.
func NewOmiseGateway(c *omise.Client) ChargeGateway {
	return omiseGateway{c: c}
}

func chargeInfo(ch *omise.Charge) ChargeInfo {
	return ChargeInfo{Status: ch.Status, Currency: ch.Currency, Amount: ch.Amount, FailureCode: ch.FailureCode}
}

func (g omiseGateway) CreateCharge(ctx context.Context, req ChargeRequest) (ChargeInfo, string, string, error) {
	ch, err := g.c.CreateCharge(ctx, omise.CreateChargeParams{
		AmountSatang: req.AmountSatang,
		Token:        req.Token,
		ReturnURI:    req.ReturnURI,
		Description:  req.PaymentPublicID,
		RefID:        req.PaymentPublicID,
		Metadata:     map[string]string{"order_id": req.OrderPublicID, "payment_id": req.PaymentPublicID},
	})
	if err != nil {
		return ChargeInfo{}, "", "", err
	}
	return chargeInfo(ch), ch.ID, ch.AuthorizeURI, nil
}

func (g omiseGateway) RetrieveCharge(ctx context.Context, chargeID string) (ChargeInfo, error) {
	ch, err := g.c.RetrieveCharge(ctx, chargeID)
	if err != nil {
		return ChargeInfo{}, err
	}
	return chargeInfo(ch), nil
}

func (g omiseGateway) FindCharge(ctx context.Context, paymentPublicID string) (*ChargeInfo, string, error) {
	ch, err := g.c.FindChargeByDescription(ctx, paymentPublicID)
	if err != nil || ch == nil {
		return nil, "", err
	}
	info := chargeInfo(ch)
	return &info, ch.ID, nil
}

func (g omiseGateway) IsDefinitive(err error) (string, bool) {
	var ae *omise.APIError
	if !omise.IsDefinitive(err) || !errors.As(err, &ae) {
		return "", false
	}
	return ae.Code, true
}

// gatewayAuthFailure reports the HTTP status and error code of an Omise
// answer that rejected our key (401/403); status 0 means it is not one. Such
// an error names the status and code only, never the key.
func gatewayAuthFailure(err error) (status int, code string) {
	var ae *omise.APIError
	if !omise.IsAuthFailure(err) || !errors.As(err, &ae) {
		return 0, ""
	}
	return ae.Status, ae.Code
}

// logGatewayErr logs a failed Omise call at warn, or at error when Omise
// rejected our key, which needs someone to fix OMISE_SECRET_KEY.
func logGatewayErr(log *zap.Logger, msg string, err error, fields ...zap.Field) {
	if st, _ := gatewayAuthFailure(err); st != 0 {
		log.Error(msg+": omise rejected the API key; check OMISE_SECRET_KEY",
			append(fields, zap.Int("status", st), zap.Error(err))...)
		return
	}
	log.Warn(msg, append(fields, zap.Error(err))...)
}

// omiseRefunds adapts the Omise client to RefundGateway.
type omiseRefunds struct {
	c *omise.Client
}

// NewOmiseRefundGateway wraps an Omise client as the refund gateway.
func NewOmiseRefundGateway(c *omise.Client) RefundGateway {
	return omiseRefunds{c: c}
}

func (g omiseRefunds) ListRefunds(ctx context.Context, chargeID string) ([]GatewayRefund, error) {
	rs, err := g.c.ListRefunds(ctx, chargeID)
	if err != nil {
		return nil, err
	}
	out := make([]GatewayRefund, len(rs))
	for i, r := range rs {
		out[i] = GatewayRefund{ID: r.ID, Metadata: stringMetadata(r)}
	}
	return out, nil
}

// stringMetadata keeps a refund's string metadata values; others (a number
// set in the dashboard, say) are never ours and are dropped.
func stringMetadata(r omise.Refund) map[string]string {
	out := make(map[string]string, len(r.Metadata))
	for k := range r.Metadata {
		if v, ok := r.MetaString(k); ok {
			out[k] = v
		}
	}
	return out
}

func (g omiseRefunds) CreateRefund(ctx context.Context, chargeID string, satang int64, meta map[string]string) (string, error) {
	r, err := g.c.CreateRefund(ctx, chargeID, satang, meta)
	if err != nil {
		return "", err
	}
	return r.ID, nil
}
