import { isDateKey } from "@/lib/bangkok-time";

/** Next.js page `searchParams` value. */
export type SearchParamValue = string | string[] | undefined;

/** The first value of a query parameter (`?a=1&a=2` → "1"). */
export function firstParam(value: SearchParamValue): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}

/**
 * A date param that may prefill a form: a real `YYYY-MM-DD` day that is not
 * before `today`. Anything else is undefined, so the form falls back to today.
 */
export function prefillDate(value: string | undefined, today: string): string | undefined {
  return value !== undefined && isDateKey(value) && value >= today ? value : undefined;
}
