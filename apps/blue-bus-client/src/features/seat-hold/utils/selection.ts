import type { Seat, SeatMap } from "../types";

/**
 * The most seats one booking can take (README A4). The number of seats picked
 * is the passenger count; the API enforces the same cap per leg.
 */
export const MAX_SEATS_PER_BOOKING = 6;

/** The seats the visitor picked, in the order picked. Not held until Continue. */
export interface Selection {
  seatNos: string[];
}

export const EMPTY_SELECTION: Selection = { seatNos: [] };

export type ToggleRejection = "full" | "unavailable";

/**
 * A seat can be picked when it is available, or when it is one of the user's
 * own held seats (`own`, from their current hold; empty when signed out).
 */
export function isSelectable(seat: Seat, own: ReadonlySet<string>): boolean {
  return seat.status === "available" || own.has(seat.seatNo);
}

/**
 * True when the seat is free to pick but the selection is at its cap, so the
 * seat is shown as not selectable (a tap answers "full"). `max` is the
 * per-booking cap, or a round trip's return leg capped at the outbound count.
 */
export function isLimitBlocked(
  sel: Selection,
  seat: Seat,
  own: ReadonlySet<string>,
  max = MAX_SEATS_PER_BOOKING,
): boolean {
  return sel.seatNos.length >= max && !sel.seatNos.includes(seat.seatNo) && isSelectable(seat, own);
}

/**
 * Picks or drops a seat. Dropping always works; picking needs a free seat and
 * room under the cap (`max`, the per-booking cap by default).
 */
export function toggleSeat(
  sel: Selection,
  seat: Seat,
  own: ReadonlySet<string>,
  max = MAX_SEATS_PER_BOOKING,
): { selection: Selection; rejected?: ToggleRejection } {
  if (sel.seatNos.includes(seat.seatNo)) {
    return { selection: { seatNos: sel.seatNos.filter((n) => n !== seat.seatNo) } };
  }
  if (!isSelectable(seat, own)) return { selection: sel, rejected: "unavailable" };
  if (sel.seatNos.length >= max) return { selection: sel, rejected: "full" };
  return { selection: { seatNos: [...sel.seatNos, seat.seatNo] } };
}

/**
 * Drops picked seats that are no longer selectable on the latest map and
 * names them (SSE-03). Returns the same selection when nothing was lost.
 */
export function reconcile(
  sel: Selection,
  map: SeatMap,
  own: ReadonlySet<string>,
): { selection: Selection; lost: string[] } {
  const bySeat = new Map(map.seats.map((s) => [s.seatNo, s]));
  const lost = sel.seatNos.filter((n) => {
    const s = bySeat.get(n);
    return !s || !isSelectable(s, own);
  });
  if (lost.length === 0) return { selection: sel, lost };
  return { selection: { seatNos: sel.seatNos.filter((n) => !lost.includes(n)) }, lost };
}

/**
 * The selection to start from when the page opens with `?seats=` (after
 * sign-in) or with the user's own held seats: seats still selectable, without
 * repeats, capped at `max` (the per-booking maximum by default).
 */
export function preselect(
  seatNos: string[],
  map: SeatMap,
  own: ReadonlySet<string>,
  max = MAX_SEATS_PER_BOOKING,
): Selection {
  const bySeat = new Map(map.seats.map((s) => [s.seatNo, s]));
  const picked: string[] = [];
  for (const n of seatNos) {
    if (picked.length >= max) break;
    const s = bySeat.get(n);
    if (s && isSelectable(s, own) && !picked.includes(n)) picked.push(n);
  }
  return { seatNos: picked };
}

/**
 * The seats to preselect when the map opens: `?seats=` from the url (after
 * sign-in) wins; otherwise the user's own held seats on this trip (H24).
 */
export function startingSeats(initialSeats: string[], own: ReadonlySet<string>): string[] {
  return initialSeats.length > 0 ? initialSeats : [...own];
}
