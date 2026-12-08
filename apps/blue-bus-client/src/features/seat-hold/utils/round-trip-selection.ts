import { fromSatang, toSatang } from "@/lib/money";
import { EMPTY_SELECTION, MAX_SEATS_PER_BOOKING, type Selection } from "./selection";

/** Why the outbound seat count changed. */
export type OutboundChange =
  /** The user picked or dropped an outbound seat. */
  | "toggle"
  /** Seats left without the user: taken at hold time or live, a short preselect. */
  | "loss";

/**
 * The return leg after the outbound seat count went from `from` to `to`
 * (Review Focus 1). Only the user's own outbound drop that leaves the return
 * with more seats than the outbound clears it (the page says so). A loss
 * keeps the return as it is (Decision 3: a failed hold removes only the lost
 * seats): the bar then asks for more outbound seats. Fewer or equal return
 * seats are always kept; the return tab then asks for the missing ones.
 */
export function fitReturnToOutbound(
  ret: Selection,
  change: { cause: OutboundChange; from: number; to: number },
): { selection: Selection; cleared: boolean } {
  const userDrop = change.cause === "toggle" && change.to < change.from;
  if (userDrop && ret.seatNos.length > change.to) {
    return { selection: EMPTY_SELECTION, cleared: true };
  }
  return { selection: ret, cleared: false };
}

/**
 * The most seats the return may take: the outbound count once the outbound
 * selection has synced with its map (0 included: pick the outbound first);
 * until then the url's `?seats=` count, or the per-booking cap. An empty
 * outbound with own seats (a hold or pending booking that arrived after the
 * maps) is about to preselect them in this very render, so their count caps
 * the return; otherwise the return's own preselection would be cut to 0.
 */
export function returnMax(outbound: {
  synced: boolean;
  count: number;
  initialCount: number;
  ownCount: number;
}): number {
  if (!outbound.synced) return outbound.initialCount || MAX_SEATS_PER_BOOKING;
  if (outbound.count === 0 && outbound.ownCount > 0) return outbound.ownCount;
  return outbound.count;
}

/**
 * Which leg still needs seats so both legs match: the return when it has
 * fewer than the outbound, the outbound when a loss left it with fewer than
 * the return. Null when they match, or before the outbound has seats and the
 * return has none.
 */
export function legShortfall(
  n: number,
  k: number,
): { leg: "outbound" | "return"; more: number } | null {
  if (k > n) return { leg: "outbound", more: k - n };
  if (n > 0 && k < n) return { leg: "return", more: n - k };
  return null;
}

/**
 * The "pick k more" notice on the return tab: the shortfall, except while
 * the taken-seats error shows (R11): that error already says how many to
 * pick again, so the page shows only it.
 */
export function needNotice(
  n: number,
  k: number,
  takenShowing: boolean,
): ReturnType<typeof legShortfall> {
  return takenShowing ? null : legShortfall(n, k);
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

interface LegPick {
  seatNos: string[];
  /** Seats taken meanwhile, still to be named on that leg. */
  lost: string[];
}

interface LegTabState {
  /** Seats picked on the leg. */
  count: number;
  /** A hidden leg with all its seats: ticked, its seats shown. */
  done: boolean;
  /** A hidden leg that lost a seat meanwhile. */
  flagged: boolean;
  /** The seats the tab shows (once done). */
  seats: string[];
}

/**
 * What the "ขาไป · N ที่" and "ขากลับ · k/N" tabs show (Review Focus 1): the
 * return counts against the outbound (`of`), so it stops being done as soon
 * as the outbound grows. After an outbound loss the return can have more
 * seats than the outbound (`over`, read as "ขากลับ · k ที่"): then neither
 * leg is done. The open tab is never ticked or flagged.
 */
export function legTabStates(
  active: 0 | 1,
  [out, ret]: [LegPick, LegPick],
): [LegTabState, LegTabState & { of: number; over: boolean }] {
  const n = out.seatNos.length;
  const k = ret.seatNos.length;
  const outDone = active !== 0 && n > 0 && k <= n;
  const retDone = active !== 1 && n > 0 && k === n;
  return [
    {
      count: n,
      done: outDone,
      flagged: active !== 0 && out.lost.length > 0,
      seats: outDone ? out.seatNos : [],
    },
    {
      count: k,
      over: k > n,
      of: n,
      done: retDone,
      flagged: active !== 1 && ret.lost.length > 0,
      seats: retDone ? ret.seatNos : [],
    },
  ];
}
