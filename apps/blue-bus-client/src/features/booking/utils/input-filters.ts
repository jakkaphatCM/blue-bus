import type { IdDocType } from "@/types/booking";

// Typing filters: stop a field at the longest value the schema could accept
// while letting people type and paste their usual separators. The schema stays
// the authority on validity; these only cap and clean what gets in.

export const NATIONAL_ID_DIGITS = 13;
export const PASSPORT_MAX = 9;
export const PHONE_DIGITS = 10;

/** Keeps `allowed` characters and ends the value at the `max`th counted one. */
function capped(raw: string, allowed: RegExp, counted: RegExp, max: number): string {
  let out = "";
  let count = 0;
  for (const ch of raw) {
    if (!allowed.test(ch)) continue;
    if (counted.test(ch)) {
      count++;
    }
    out += ch;
    if (count === max) break;
  }
  return out;
}

/** Digits, spaces and dashes; at most 13 digits. */
export function filterNationalId(raw: string): string {
  return capped(raw, /^[\d\s-]$/u, /^\d$/u, NATIONAL_ID_DIGITS);
}

/** Latin letters, digits and spaces; at most 9 letters or digits. Case is kept. */
export function filterPassport(raw: string): string {
  return capped(raw, /^[A-Za-z\d\s]$/u, /^[A-Za-z\d]$/u, PASSPORT_MAX);
}

export function filterIdNumber(type: IdDocType, raw: string): string {
  return type === "national_id" ? filterNationalId(raw) : filterPassport(raw);
}

/** Digits, spaces and dashes; at most 10 digits. */
export function filterPhone(raw: string): string {
  return capped(raw, /^[\d\s-]$/u, /^\d$/u, PHONE_DIGITS);
}
