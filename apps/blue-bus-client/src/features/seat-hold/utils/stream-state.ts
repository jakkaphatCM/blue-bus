export type StreamState = "connecting" | "live" | "reconnecting" | "degraded";

export interface StreamStatus {
  state: StreamState;
  /** Errors since the last successful open. */
  failures: number;
}

export type StreamAction = "open" | "error";

/** Consecutive failures without an `open` after which the map falls back to polling. */
export const DEGRADE_AFTER_FAILURES = 3;

/** How often the degraded map reloads its snapshot. */
export const DEGRADED_POLL_MS = 10_000;

/** Waits before recreating a stream the browser gave up on; the last value repeats. */
export const RETRY_DELAYS_MS = [1000, 2000, 5000, 10000] as const;

export const INITIAL_STREAM_STATUS: StreamStatus = { state: "connecting", failures: 0 };

export function streamReducer(s: StreamStatus, a: StreamAction): StreamStatus {
  if (a === "open") return { state: "live", failures: 0 };
  const failures = s.failures + 1;
  return { state: failures >= DEGRADE_AFTER_FAILURES ? "degraded" : "reconnecting", failures };
}

/** The wait before retry number `attempt` (0-based). */
export function retryDelayMs(attempt: number): number {
  return RETRY_DELAYS_MS[Math.min(attempt, RETRY_DELAYS_MS.length - 1)] ?? 10_000;
}
