import { SEAT_STATUSES, type SeatEvent, type SeatMap, type SeatStatus } from "../types";

/**
 * Applies a live seat event when it is newer than what the map holds. Returns
 * the same map when nothing changed (older or equal version, unknown seat), so
 * callers can skip a cache write.
 */
export function applySeatEvent(map: SeatMap, e: SeatEvent): SeatMap {
  const i = map.seats.findIndex((s) => s.seatNo === e.seatNo);
  const current = map.seats[i];
  if (!current || e.version <= current.version) return map;
  const seats = map.seats.slice();
  seats[i] = { ...current, status: e.status, version: e.version };
  return { ...map, seats };
}

/**
 * Merges a fresh snapshot into the live map. A seat whose live version is
 * strictly newer is kept, so a slow snapshot never rolls back an event that
 * arrived while it was in flight. On an equal version the snapshot wins: it
 * reflects deadline-based hold expiry, which the trigger never announces.
 * Every other field comes from the snapshot.
 */
export function mergeSnapshot(live: SeatMap | undefined, next: SeatMap): SeatMap {
  if (!live) return next;
  const liveBySeat = new Map(live.seats.map((s) => [s.seatNo, s]));
  const seats = next.seats.map((s) => {
    const l = liveBySeat.get(s.seatNo);
    return l && l.version > s.version ? l : s;
  });
  return { ...next, seats };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

/** Parses an `event: seat` payload; anything malformed is null and gets dropped. */
export function parseSeatEvent(data: string): SeatEvent | null {
  let value: unknown;
  try {
    value = JSON.parse(data);
  } catch {
    return null;
  }
  if (
    !isRecord(value) ||
    typeof value.seatNo !== "string" ||
    typeof value.version !== "number" ||
    !SEAT_STATUSES.includes(value.status as SeatStatus)
  ) {
    return null;
  }
  return { seatNo: value.seatNo, status: value.status as SeatStatus, version: value.version };
}
