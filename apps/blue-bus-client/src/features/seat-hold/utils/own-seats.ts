import type { Hold } from "@/types/hold";
import type { SeatMap } from "../types";

/**
 * How long an expired hold's seats may still count as the user's own, and
 * when the client refetches its current hold after the deadline: the
 * sweeper's 10 s interval plus a margin.
 */
export const EXPIRED_HOLD_GRACE_MS = 15_000;

/**
 * The user's own held seats on `tripId` at `nowMs` (device clock; `offsetMs`
 * turns it into the server's). While the hold is live they are the leg's
 * seats. After the deadline, and only within the grace, a seat stays own
 * while the live map still shows it held (not yet swept); anything else
 * means it is no longer this user's, so the selection can drop it.
 */
export function ownSeatsFor(
  hold: Hold | null | undefined,
  tripId: string,
  map: SeatMap | undefined,
  nowMs: number,
  offsetMs: number,
): string[] {
  const leg = hold?.legs.find((l) => l.trip.id === tripId);
  if (!hold || !leg) return [];
  const pastDeadline = nowMs + offsetMs - Date.parse(hold.expiresAt);
  if (pastDeadline < 0) return leg.seatNos;
  if (pastDeadline > EXPIRED_HOLD_GRACE_MS || !map) return [];
  const held = new Set(map.seats.filter((s) => s.status === "held").map((s) => s.seatNo));
  return leg.seatNos.filter((n) => held.has(n));
}
