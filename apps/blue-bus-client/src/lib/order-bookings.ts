import type { Order, OrderBooking } from "@/types/order";

/**
 * The order's bookings in departure order (outbound, then return): the one
 * place the client orders an order's bookings.
 */
export function bookingsByDeparture(order: Pick<Order, "bookings">): OrderBooking[] {
  return [...order.bookings].sort(
    (a, b) => Date.parse(a.trip.departureAt) - Date.parse(b.trip.departureAt),
  );
}

/** The order's bookings' references in departure order. */
export function orderReferences(order: Pick<Order, "bookings">): string[] {
  return bookingsByDeparture(order).map((b) => b.reference);
}
