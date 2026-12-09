import type { Booking, Payment, PaymentStatus } from "@/types/booking";
import type { Order } from "@/types/order";

/** The newest payment attempt (the API lists them newest first). */
export function latestPayment(o: Order): Payment | undefined {
  return o.payments[0];
}

/**
 * The one rule behind both checks below: the latest attempt is pending, or
 * it already succeeded while the order or booking still reads
 * `pending_payment` (a read caught mid-confirm; the next one shows it paid).
 */
function awaiting(latest: PaymentStatus | null | undefined, pending: boolean): boolean {
  return latest === "pending" || (latest === "succeeded" && pending);
}

/**
 * The order still waits for its payment result. Pages keep polling and keep
 * the wait while this holds.
 */
export function isAwaitingResult(o: Order | undefined): boolean {
  if (o === undefined) return false;
  return awaiting(latestPayment(o)?.status, o.status === "pending_payment");
}

/**
 * The booking's order still waits for its payment result, read from the
 * booking alone (`latestPaymentStatus` is the order's newest attempt). A
 * booking refunded on its own keeps `latestPaymentStatus` `succeeded`, but it
 * is no longer pending, so it never reads as awaiting.
 */
export function isBookingAwaiting(b: Pick<Booking, "status" | "latestPaymentStatus">): boolean {
  return awaiting(b.latestPaymentStatus, b.status === "pending_payment");
}
