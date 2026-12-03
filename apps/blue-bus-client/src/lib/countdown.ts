// The hold countdown is judged by the server's clock: the client learns the
// offset between its clock and the server's from `serverTime` and the moment
// the response arrived, so a device clock that is wrong by minutes still
// shows the right remaining time (Review Focus 5).

/** What a countdown needs: the server's deadline and clock, and when they arrived. */
export interface Deadline {
  expiresAt: string;
  serverTime: string;
  /** `Date.now()` when the response arrived; pairs with `serverTime`. */
  receivedAt: number;
  /** Full length, when known; otherwise `DEFAULT_HOLD_MS`. */
  totalMs?: number;
}

export type CountdownTone = "active" | "lastMinute" | "expired";

/** Fallback hold length when this client did not create the hold. */
export const DEFAULT_HOLD_MS = 600_000;
const LAST_MINUTE_MS = 60_000;

/** Server clock minus device clock, in ms. */
export function clockOffsetMs(serverTimeIso: string, receivedAtMs: number): number {
  return Date.parse(serverTimeIso) - receivedAtMs;
}

/** Time left until `expiresAt` on the server's clock; never negative. */
export function remainingMs(expiresAtIso: string, offsetMs: number, nowMs: number): number {
  return Math.max(0, Date.parse(expiresAtIso) - (nowMs + offsetMs));
}

/** "09:42". A partial second counts as a whole one, so "00:00" means time is up. */
export function formatMmSs(ms: number): string {
  const total = Math.ceil(Math.max(0, ms) / 1000);
  const mm = String(Math.floor(total / 60)).padStart(2, "0");
  const ss = String(total % 60).padStart(2, "0");
  return `${mm}:${ss}`;
}

export function countdownTone(ms: number): CountdownTone {
  if (ms <= 0) return "expired";
  return ms < LAST_MINUTE_MS ? "lastMinute" : "active";
}

/** Share of the hold still left, 0–1, for the progress bar. */
export function countdownProgress(ms: number, totalMs: number | undefined): number {
  const total = totalMs !== undefined && totalMs > 0 ? totalMs : DEFAULT_HOLD_MS;
  return Math.min(1, Math.max(0, ms / total));
}
