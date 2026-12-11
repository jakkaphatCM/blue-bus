import type { BookingAttempt, PaymentStatus } from "../types";

export interface AttemptsSummary {
  count: number;
  /** The newest attempt's shown status. */
  status: PaymentStatus;
  /** Its result time, or its send time while it has no result. */
  at: string;
}

/**
 * The D-m one-liner's facts: how many attempts and the latest one. Attempts
 * arrive newest first. Null when there is none.
 */
export function attemptsSummary(attempts: BookingAttempt[]): AttemptsSummary | null {
  const latest = attempts[0];
  if (!latest) return null;
  return {
    count: attempts.length,
    status: latest.status,
    at: latest.resolvedAt ?? latest.createdAt,
  };
}
