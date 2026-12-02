export const MIN_PAX = 1;
export const MAX_PAX = 6;

const SEAT_NO = /^\d{1,2}[A-Z]$/;

/** `?pax=`: a whole number clamped to 1–6; anything unreadable is 1. */
export function parsePax(value: string | undefined): number {
  const n = Number.parseInt(value ?? "", 10);
  if (Number.isNaN(n)) return MIN_PAX;
  return Math.min(MAX_PAX, Math.max(MIN_PAX, n));
}

/** `?seats=6A,6B`: well-formed seat numbers, upper-cased, without repeats. */
export function parseSeatList(value: string | undefined): string[] {
  const out: string[] = [];
  for (const raw of (value ?? "").split(",")) {
    const n = raw.trim().toUpperCase();
    if (SEAT_NO.test(n) && !out.includes(n)) out.push(n);
  }
  return out;
}
