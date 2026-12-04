import type { ApiError } from "@/lib/api-error";
import type { PayStage } from "./payment-state";

/** An Idempotency-Key and the booking's latest attempt id when it was made. */
export interface AttemptKey {
  key: string;
  latestId: string | null;
}

/**
 * The Idempotency-Key for this submit on /pay, tied to the attempt it was
 * made for. It is reused while the booking's latest attempt is the one it was
 * made after: a double click, or a retry after an error (a refusal made no
 * attempt; after a network error or a 5xx the retry gets any attempt the lost
 * request made instead of a second one). Once the booking shows a newer
 * attempt, that attempt may be this key's (made by a request whose answer was
 * lost) and the API would replay it whatever the new body says, so a new key
 * is made. The page also drops the key (`null`) after a 2xx.
 */
export function keyForSubmit(
  prev: AttemptKey | null,
  latestId: string | null,
  newKey: () => string,
): AttemptKey {
  if (prev !== null && prev.latestId === latestId) return prev;
  return { key: newKey(), latestId };
}

export interface SubmitErrorAction {
  /** Reload the booking: it may now have an attempt to wait for, or be closed. */
  refetch: boolean;
  /** The booking cannot be paid any more; the message stays and submit is off. */
  blocksSubmit: boolean;
}

/** What the pay page does after `POST …/payments` failed, besides showing the message. */
export function submitErrorAction(error: ApiError): SubmitErrorAction {
  // The booking is no longer pending (confirmed, expired, cancelled): the
  // reload moves the page to "closed", which goes to the booking page that
  // shows why. The message stays until then.
  if (error.code === "BOOKING_NOT_PAYABLE") return { refetch: true, blocksSubmit: true };
  // The booking is still pending, so a reload would change nothing.
  if (error.code === "TRIP_NOT_BOOKABLE") return { refetch: false, blocksSubmit: true };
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
