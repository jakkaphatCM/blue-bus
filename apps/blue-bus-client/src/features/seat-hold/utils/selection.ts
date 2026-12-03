import type { Seat, SeatMap } from "../types";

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

/** Picks or drops a seat. Dropping always works; picking needs a free seat and room. */
export function toggleSeat(
  sel: Selection,
  seat: Seat,
  pax: number,
  own: ReadonlySet<string>,
): { selection: Selection; rejected?: ToggleRejection } {
  if (sel.seatNos.includes(seat.seatNo)) {
    return { selection: { seatNos: sel.seatNos.filter((n) => n !== seat.seatNo) } };
  }
  if (!isSelectable(seat, own)) return { selection: sel, rejected: "unavailable" };
  if (sel.seatNos.length >= pax) return { selection: sel, rejected: "full" };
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
 * sign-in): seats still selectable, without repeats, capped at `pax`.
 */
export function preselect(
  seatNos: string[],
  map: SeatMap,
  pax: number,
  own: ReadonlySet<string>,
): Selection {
  const bySeat = new Map(map.seats.map((s) => [s.seatNo, s]));
  const picked: string[] = [];
  for (const n of seatNos) {
    if (picked.length >= pax) break;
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
