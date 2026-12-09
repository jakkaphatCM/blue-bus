package enums

// OrderStatus is the stored state of an order (one checkout: hold, payment
// deadline, total and payment attempts). The shown status is derived from the
// deadline (see models.Order.StatusAt).
type OrderStatus string

const (
	OrderStatusPendingPayment OrderStatus = "pending_payment"
	OrderStatusPaid           OrderStatus = "paid"
	OrderStatusExpired        OrderStatus = "expired"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

func (s OrderStatus) Valid() bool {
	switch s {
	case OrderStatusPendingPayment, OrderStatusPaid, OrderStatusExpired, OrderStatusCancelled:
		return true
	}
	return false
}
