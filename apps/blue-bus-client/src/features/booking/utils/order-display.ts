import { bookingsByDeparture } from "@/lib/order-bookings";
import type { Order, OrderStatus } from "@/types/order";

/** Which message the order page leads with; null while the order awaits payment. */
export type OrderNotice =
  "paid" | "refundRequired" | "tripCancelRefund" | "expired" | "cancelled" | null;

/**
 * The order page's notice, first match wins. The payment summary comes
 * first: `refunded` on an order only ever means the trip-cancel refund of the
 * whole attempt, and a success that could not confirm (`refund_required`)
 * outranks the order's own status.
 */
export function orderNotice(o: Order): OrderNotice {
  if (o.paymentStatus === "refunded") return "tripCancelRefund";
  if (o.paymentStatus === "refund_required") return "refundRequired";
  if (o.status === "paid") return "paid";
  if (o.status === "expired") return "expired";
  if (o.status === "cancelled") return "cancelled";
  return null;
}

/** Every seat of the order, booking by booking in departure order. */
export function orderSeatNos(o: Pick<Order, "bookings">): string[] {
  return bookingsByDeparture(o).flatMap((b) => b.seats.map((s) => s.seatNo));
}

/** The order status badge on the order page. */
export const ORDER_BADGE: Record<OrderStatus, string> = {
  pending_payment: "border-warn-border bg-warn-subtle text-warn-foreground",
  paid: "border-success-border bg-success-subtle text-success-foreground",
  expired: "border-danger-border bg-danger-subtle text-danger-foreground",
  cancelled: "border-line bg-neutral-subtle text-neutral-foreground",
};
