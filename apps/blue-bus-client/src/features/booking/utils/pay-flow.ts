import type { ApiError } from "@/lib/api-error";
import type { PayStage } from "./payment-state";

export type SubmitResult = { ok: true } | { ok: false; error: ApiError };

/**
 * The Idempotency-Key for the next submit on /pay. Once the API answered with
 * an attempt, the key is spent and the next attempt needs a new one. After an
 * error the key stays: a refusal made no attempt, and after a network error
 * or a 5xx one may exist, so a retry with the same key gets that attempt back
 * instead of starting a second.
 */
export function keyAfterSubmit(key: string, result: SubmitResult, newKey: () => string): string {
  return result.ok ? newKey() : key;
}

export interface SubmitErrorAction {
  /** Reload the booking: it may now have an attempt to wait for. */
  refetch: boolean;
  /** The booking cannot be paid any more; the message stays and submit is off. */
  blocksSubmit: boolean;
}

const FINAL_CODES = new Set(["BOOKING_NOT_PAYABLE", "TRIP_NOT_BOOKABLE"]);

/** What the pay page does after `POST …/payments` failed, besides showing the message. */
export function submitErrorAction(error: ApiError): SubmitErrorAction {
  if (FINAL_CODES.has(error.code)) return { refetch: false, blocksSubmit: true };
  // PAYMENT_IN_PROGRESS: another tab's attempt is pending, wait for it (Review Focus 4).
  const unknown = error.status === 0 || error.status >= 500;
  return { refetch: unknown || error.code === "PAYMENT_IN_PROGRESS", blocksSubmit: false };
}

/**
 * Whether a submit error survives a stage change. PAYMENT_IN_PROGRESS
 * explains the wait that follows it, so it stays while waiting; any other
 * error is stale once the page waits, and every error is once a result
 * arrives.
 */
export function keepSubmitError(
  code: string,
  prev: PayStage | null,
  next: PayStage | null,
): boolean {
  if (next === "waiting") return code === "PAYMENT_IN_PROGRESS";
  return prev !== "waiting";
}
