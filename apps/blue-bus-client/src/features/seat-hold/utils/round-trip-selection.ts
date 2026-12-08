import { fromSatang, toSatang } from "@/lib/money";
import { EMPTY_SELECTION, type Selection } from "./selection";

/**
 * The return leg after the outbound seat count changed (Review Focus 1): the
 * return may never have more seats than the outbound, so a return that now
 * does is cleared (the page tells the user). Fewer or equal is kept as is;
 * the return tab then asks for the missing seats.
 */
export function fitReturnToOutbound(
  ret: Selection,
  outboundCount: number,
): { selection: Selection; cleared: boolean } {
  if (ret.seatNos.length > outboundCount) return { selection: EMPTY_SELECTION, cleared: true };
  return { selection: ret, cleared: false };
}

/** The bar's total over every leg: each leg's per-seat price times its seats. */
export function legsTotal(legs: { price: string; count: number }[]): string {
  return fromSatang(legs.reduce((sum, leg) => sum + toSatang(leg.price) * leg.count, 0));
}

/**
 * The tab to open on (Review Focus 5): the return (1) when the url brings
 * outbound seats but fewer return seats, so the user finishes the return;
 * otherwise the outbound (0).
 */
export function initialTab(initial: { seats: string[]; returnSeats: string[] }): 0 | 1 {
  return initial.seats.length > 0 && initial.returnSeats.length < initial.seats.length ? 1 : 0;
}
