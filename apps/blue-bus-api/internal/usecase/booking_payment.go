package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// bookingPayment reads what a booking's payment status is judged from: its
// order, the order's attempts (newest first) and the booking's own refund
// (nil when none). It is the one read used by the booking view, check-in and
// the cancellation review. It takes no locks; repository errors are returned
// as they are.
func bookingPayment(ctx context.Context, orders repository.OrderRepository, payments repository.PaymentRepository,
	b *models.Booking) (*models.Order, []models.Payment, *models.BookingRefund, error) {
	o, err := orders.FindByID(ctx, b.OrderID)
	if err != nil {
		return nil, nil, nil, err
	}
	ps, err := payments.ListByOrder(ctx, o.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	refunds, err := payments.RefundsByBookings(ctx, []uint{b.ID})
	if err != nil {
		return nil, nil, nil, err
	}
	if r, ok := refunds[b.ID]; ok {
		return o, ps, &r, nil
	}
	return o, ps, nil, nil
}

// latestPaymentStatus is the shown status of the order's newest attempt (ps
// is newest first), nil when there is none.
func latestPaymentStatus(o *models.Order, ps []models.Payment, now time.Time) *enums.PaymentStatus {
	if len(ps) == 0 {
		return nil
	}
	s := ps[0].ShownStatusOn(*o, now)
	return &s
}

// bookingRefundView is the booking's refund as shown, nil when none.
func bookingRefundView(r *models.BookingRefund) *BookingRefundView {
	if r == nil {
		return nil
	}
	return &BookingRefundView{Amount: r.Amount, RefundedAt: r.CreatedAt}
}

// pendingOrderView is what one payment of o covers at now, or nil once o no
// longer awaits payment (models.Order.StatusAt). bs are o's bookings in
// ListByOrder order; self is left out.
func pendingOrderView(o *models.Order, bs []models.Booking, self uint, now time.Time) *PendingOrderView {
	if o.StatusAt(now) != enums.OrderStatusPendingPayment {
		return nil
	}
	v := &PendingOrderView{Total: o.Total, Others: []PendingOrderBookingView{}}
	for i := range bs {
		if bs[i].ID != self && bs[i].OrderID == o.ID {
			v.Others = append(v.Others, PendingOrderBookingView{Reference: bs[i].Reference, Total: bs[i].Total})
		}
	}
	return v
}
