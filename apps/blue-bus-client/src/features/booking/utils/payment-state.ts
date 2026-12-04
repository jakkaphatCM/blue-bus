import { isAwaitingResult, latestPayment } from "@/lib/booking-payment";
import type { Booking } from "@/types/booking";

export type PayStage = "form" | "waiting" | "closed";

/**
 * What /bookings/[id]/pay shows. A pending attempt wins even at zero, so a
 * reload mid-wait (or a late-callback attempt) keeps its wait and never offers
 * a second payment.
 */
export function payStage(b: Booking, remainingMs: number): PayStage {
  if (isAwaitingResult(b)) return "waiting";
  if (b.status !== "pending_payment" || remainingMs <= 0) return "closed";
  return "form";
}

/** How long after the deadline a late callback may still land (client poll window). */
export const LATE_RESULT_WINDOW_MS = 30_000;

/**
 * An expired booking whose latest attempt still reads `expired` (a pending
 * attempt on a dead booking) may be about to turn `refund_required`: keep
 * polling for a short window after the deadline.
 */
export function shouldPollForLateResult(b: Booking, serverNowMs: number): boolean {
  if (b.status !== "expired") return false;
  if (latestPayment(b)?.status !== "expired") return false;
  return serverNowMs < Date.parse(b.expiresAt) + LATE_RESULT_WINDOW_MS;
}
