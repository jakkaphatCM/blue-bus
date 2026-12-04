import type { Booking, Payment } from "@/types/booking";

/** The newest payment attempt (the API lists them newest first). */
export function latestPayment(b: Booking): Payment | undefined {
  return b.payments[0];
}

/**
 * The booking still waits for its payment result: the latest attempt is
 * pending, or it already succeeded while the booking still reads
 * `pending_payment` (a read caught mid-confirm; the next one shows it
 * confirmed). Pages keep polling and keep the wait while this holds.
 */
export function isAwaitingResult(b: Booking | undefined): boolean {
  if (b === undefined) return false;
  const status = latestPayment(b)?.status;
  return status === "pending" || (status === "succeeded" && b.status === "pending_payment");
}
