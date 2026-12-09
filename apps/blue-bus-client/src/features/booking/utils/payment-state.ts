import { isAwaitingResult, latestPayment } from "@/lib/order-payment";
import type { Booking, PaymentStatus } from "@/types/booking";
import type { Order } from "@/types/order";

export type PayStage = "form" | "waiting" | "closed";

/**
 * What /orders/[id]/pay shows. A pending attempt wins even at zero, so a
 * reload mid-wait (or a late-callback attempt) keeps its wait and never offers
 * a second payment.
 */
export function payStage(o: Order, remainingMs: number): PayStage {
  if (isAwaitingResult(o)) return "waiting";
  if (o.status !== "pending_payment" || remainingMs <= 0) return "closed";
  return "form";
}

/** How long after the deadline a late callback may still land (client poll window). */
export const LATE_RESULT_WINDOW_MS = 30_000;

/**
 * The one late-result rule: an expired order (or booking of one) whose
 * latest attempt still reads `expired` (a pending attempt on a dead order)
 * may be about to turn `refund_required`, so keep polling for a short window
 * after the deadline.
 */
function lateResultPossible(
  expired: boolean,
  latest: PaymentStatus | null | undefined,
  expiresAt: string,
  serverNowMs: number,
): boolean {
  if (!expired || latest !== "expired") return false;
  return serverNowMs < Date.parse(expiresAt) + LATE_RESULT_WINDOW_MS;
}

/** `lateResultPossible` for an order. */
export function shouldPollForLateResult(o: Order, serverNowMs: number): boolean {
  return lateResultPossible(
    o.status === "expired",
    latestPayment(o)?.status,
    o.expiresAt,
    serverNowMs,
  );
}

/** `lateResultPossible` for one booking, read from its order's latest attempt status. */
export function shouldPollBookingForLateResult(
  b: Pick<Booking, "status" | "latestPaymentStatus" | "expiresAt">,
  serverNowMs: number,
): boolean {
  return lateResultPossible(
    b.status === "expired",
    b.latestPaymentStatus,
    b.expiresAt,
    serverNowMs,
  );
}
