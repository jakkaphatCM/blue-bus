import type { PendingOrderRef } from "@/lib/api-error";
import { isAwaitingResult } from "@/lib/order-payment";
import type { HoldLegInput } from "@/types/hold";
import type { Order, OrderBooking } from "@/types/order";

/** A pick that would cancel the user's pending order, waiting for consent (B6). */
export interface ReplaceBookingAsk {
  orderId: string;
  /** The order's bookings' references, in departure order. */
  references: string[];
  /** The seats the user picked, per leg in page order (outbound, then return). */
  picks: HoldLegInput[];
  /**
   * The order's payment awaits its result (P4): it cannot be replaced, so
   * the sheet only points back to it.
   */
  waitingPayment: boolean;
}

/** The order's bookings in departure order (outbound, then return). */
export function bookingsByDeparture(order: Order): OrderBooking[] {
  return [...order.bookings].sort(
    (a, b) => Date.parse(a.trip.departureAt) - Date.parse(b.trip.departureAt),
  );
}

/** The order's bookings' references in departure order. */
export function orderReferences(order: Order): string[] {
  return bookingsByDeparture(order).map((b) => b.reference);
}

/** The question for a pick that would replace this (cached) order. */
export function replaceAskFor(order: Order, picks: HoldLegInput[]): ReplaceBookingAsk {
  return {
    orderId: order.id,
    references: orderReferences(order),
    picks,
    waitingPayment: isAwaitingResult(order),
  };
}

/** The 409 `PAYMENT_IN_PROGRESS` answer to a replacing hold call. */
export function paymentInProgressAsk(
  ref: PendingOrderRef,
  picks: HoldLegInput[],
): ReplaceBookingAsk {
  return { ...ref, picks, waitingPayment: true };
}
