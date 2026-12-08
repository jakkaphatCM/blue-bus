import { seatsHref, seatsHrefForLegs } from "@/lib/trip-urls";
import type { HoldLegInput } from "@/types/hold";

const SEAT_NO = /^\d{1,2}[A-Z]$/;

/** `?seats=6A,6B`: well-formed seat numbers, upper-cased, without repeats. */
export function parseSeatList(value: string | undefined): string[] {
  const out: string[] = [];
  for (const raw of (value ?? "").split(",")) {
    const n = raw.trim().toUpperCase();
    if (SEAT_NO.test(n) && !out.includes(n)) out.push(n);
  }
  return out;
}

export { seatsHref };

/**
 * Sign-in for a visitor who pressed Continue while signed out (H20): back to
 * the same seat map afterwards (`?return=` for a round trip), with the picked
 * seats of each leg to preselect (`seats`, `returnSeats`). Commas in the
 * query stay literal, so one leg reads `/trips/{id}/seats?seats=6A,6B` as it
 * always has.
 */
export function signInForSeatsHref(picks: HoldLegInput[]): string {
  const href = seatsHrefForLegs(
    picks.map((p) => p.tripId),
    { seats: picks[0]?.seatNos, returnSeats: picks[1]?.seatNos },
  );
  const at = href.indexOf("?");
  const back = at < 0 ? href : `${href.slice(0, at)}${href.slice(at).replaceAll("%2C", ",")}`;
  return `/login?callbackUrl=${encodeURIComponent(back)}`;
}
