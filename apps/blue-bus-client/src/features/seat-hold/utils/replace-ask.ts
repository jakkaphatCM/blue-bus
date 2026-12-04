import type { PendingBookingRef } from "@/lib/api-error";
import { isAwaitingResult } from "@/lib/booking-payment";
import type { Booking } from "@/types/booking";

/** A pick that would cancel the user's pending booking, waiting for consent (B6). */
export interface ReplaceBookingAsk {
  bookingId: string;
  reference: string;
  /** The seats the user picked on this trip. */
  seatNos: string[];
  /**
   * The booking's payment awaits its result (P4): it cannot be replaced, so
   * the sheet only points back to it.
   */
  waitingPayment: boolean;
}

/** The question for a pick that would replace this (cached) booking. */
export function replaceAskFor(booking: Booking, seatNos: string[]): ReplaceBookingAsk {
  return {
    bookingId: booking.id,
    reference: booking.reference,
    seatNos,
    waitingPayment: isAwaitingResult(booking),
  };
}

/** The 409 `PAYMENT_IN_PROGRESS` answer to a replacing hold call. */
export function paymentInProgressAsk(ref: PendingBookingRef, seatNos: string[]): ReplaceBookingAsk {
  return { ...ref, seatNos, waitingPayment: true };
}
