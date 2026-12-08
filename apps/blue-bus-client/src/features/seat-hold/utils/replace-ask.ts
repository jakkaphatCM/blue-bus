import type { PendingBookingRef } from "@/lib/api-error";
import { isAwaitingResult } from "@/lib/booking-payment";
import type { Booking } from "@/types/booking";
import type { HoldLegInput } from "@/types/hold";

/** A pick that would cancel the user's pending booking, waiting for consent (B6). */
export interface ReplaceBookingAsk {
  bookingId: string;
  reference: string;
  /** The seats the user picked, per leg in page order (outbound, then return). */
  picks: HoldLegInput[];
  /**
   * The booking's payment awaits its result (P4): it cannot be replaced, so
   * the sheet only points back to it.
   */
  waitingPayment: boolean;
}

/** The question for a pick that would replace this (cached) booking. */
export function replaceAskFor(booking: Booking, picks: HoldLegInput[]): ReplaceBookingAsk {
  return {
    bookingId: booking.id,
    reference: booking.reference,
    picks,
    waitingPayment: isAwaitingResult(booking),
  };
}

/** The 409 `PAYMENT_IN_PROGRESS` answer to a replacing hold call. */
export function paymentInProgressAsk(
  ref: PendingBookingRef,
  picks: HoldLegInput[],
): ReplaceBookingAsk {
  return { ...ref, picks, waitingPayment: true };
}
