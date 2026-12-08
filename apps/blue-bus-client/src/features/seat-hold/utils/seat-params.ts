import { seatsHref } from "@/lib/trip-urls";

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
 * the same seat map afterwards, with the picked seats to preselect.
 */
export function signInForSeatsHref(tripId: string, seatNos: string[]): string {
  const back = `${seatsHref(tripId)}?seats=${seatNos.join(",")}`;
  return `/login?callbackUrl=${encodeURIComponent(back)}`;
}
