import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import type { AdminSeat, AdminSeatMap } from "../types";
import type { Translate } from "./timetable";

/** How a seat is drawn: a held seat awaiting payment is `pending`, a live customer hold `held`. */
export type SeatLook = "available" | "booked" | "pending" | "held" | "blocked";

export function seatLook(seat: AdminSeat): SeatLook {
  if (seat.state === "held") return seat.pendingPayment ? "pending" : "held";
  return seat.state;
}

/** Only a free or blocked seat can be picked: the rest belong to a customer. */
export const isSelectable = (seat: AdminSeat): boolean =>
  seat.state === "available" || seat.state === "blocked";

/** A seat that opens its booking (booked or awaiting payment). */
export const hasBooking = (seat: AdminSeat): boolean => {
  const look = seatLook(seat);
  return look === "booked" || look === "pending";
};

function seatKey(seatNo: string): [number, string] {
  return [Number.parseInt(seatNo, 10), seatNo.replace(/^\d+/, "")];
}

/** Seat order (row number, then letter): the API sorts as plain strings, `10A` before `2A`. */
export function sortSeatNos(seatNos: readonly string[]): string[] {
  return [...seatNos].sort((a, b) => {
    const [ra, la] = seatKey(a);
    const [rb, lb] = seatKey(b);
    return ra !== rb ? ra - rb : la.localeCompare(lb);
  });
}

/** Adds or removes a free or blocked seat; anything else, or a read-only map, leaves it as is. */
export function toggleSeat(
  selected: ReadonlySet<string>,
  seat: AdminSeat,
  editable: boolean,
): ReadonlySet<string> {
  if (!editable || !isSelectable(seat)) return selected;
  const next = new Set(selected);
  if (next.has(seat.seatNo)) next.delete(seat.seatNo);
  else next.add(seat.seatNo);
  return next;
}

/**
 * The selection kept to seats still free or blocked in a fresh map, so a seat a
 * customer took does not come back selected when their hold lapses. The same
 * set is returned when nothing drops.
 */
export function pruneSelection(
  selected: ReadonlySet<string>,
  map: AdminSeatMap,
): ReadonlySet<string> {
  const pickable = new Set(map.seats.filter(isSelectable).map((s) => s.seatNo));
  const kept = [...selected].filter((no) => pickable.has(no));
  return kept.length === selected.size ? selected : new Set(kept);
}

/**
 * The selection as the map stands now: free seats to block, blocked seats to
 * unblock, each in seat order. A seat a customer took since it was picked drops out.
 */
export function selectionActions(
  selected: ReadonlySet<string>,
  map: AdminSeatMap,
): { block: string[]; unblock: string[] } {
  const block: string[] = [];
  const unblock: string[] = [];
  for (const seat of map.seats) {
    if (!selected.has(seat.seatNo)) continue;
    if (seat.state === "available") block.push(seat.seatNo);
    else if (seat.state === "blocked") unblock.push(seat.seatNo);
  }
  return { block: sortSeatNos(block), unblock: sortSeatNos(unblock) };
}

export interface MapCounts {
  sold: number;
  pending: number;
  held: number;
  blocked: number;
  free: number;
}

/** The header chips, counted from the map shown so the two always agree (same split as the API's SeatCounts). */
export function seatCounts(map: AdminSeatMap): MapCounts {
  const counts: MapCounts = { sold: 0, pending: 0, held: 0, blocked: 0, free: 0 };
  for (const seat of map.seats) {
    const look = seatLook(seat);
    if (look === "booked") counts.sold++;
    else if (look === "available") counts.free++;
    else counts[look]++;
  }
  return counts;
}

/** The seats a `SEATS_UNAVAILABLE` refusal names (`fields[].params.seatNos`), in seat order; else null. */
export function blockFailureSeats(error: unknown): string[] | null {
  const parsed = parseApiError(error);
  if (parsed.code !== "SEATS_UNAVAILABLE") return null;
  for (const field of parsed.fields) {
    const seatNos = field.params?.seatNos;
    if (Array.isArray(seatNos) && seatNos.length > 0) {
      return sortSeatNos(seatNos.filter((s): s is string => typeof s === "string"));
    }
  }
  return null;
}

/**
 * The banner after a refused write: S3 for a `SEATS_UNAVAILABLE` block,
 * otherwise the error code (or, for `VALIDATION_FAILED`, its first field code).
 */
export function seatWriteFailureText(error: unknown, t: Translate): string {
  const seats = blockFailureSeats(error);
  if (seats) return t("trips.seatsPage.failure", { seats: seats.join(", ") });
  const parsed = parseApiError(error);
  const field = parsed.code === "VALIDATION_FAILED" ? parsed.fields[0] : undefined;
  return field ? t(fieldErrorMessageKey(field.code)) : t(errorMessageKey(parsed.code));
}
