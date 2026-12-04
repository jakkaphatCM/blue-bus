import type { Booking, Payment } from "@/types/booking";

/** The newest payment attempt (the API lists them newest first). */
export function latestPayment(b: Booking): Payment | undefined {
  return b.payments[0];
}

/** The latest attempt is still waiting for its callback. */
export function isAwaitingResult(b: Booking | undefined): boolean {
  return b !== undefined && latestPayment(b)?.status === "pending";
}
