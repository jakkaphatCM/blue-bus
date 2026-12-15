import { z } from "zod";
import { addDays, isDateKey } from "@/lib/bangkok-time";

export interface TripQuery {
  from: string;
  to: string;
  date: string;
}

export type TripType = "one-way" | "round";

/**
 * What the search form submits. The passenger count is not part of it: it is
 * the number of seats picked on the seat map. A round trip also carries the
 * return date (`YYYY-MM-DD`).
 */
export type SearchCriteria = TripQuery & { returnDate?: string };

/** The search form's fields. `returnDate` is "" and ignored for one-way. */
export interface SearchFormValues {
  from: string;
  to: string;
  date: string;
  tripType: TripType;
  returnDate: string;
}

/**
 * Validation for the search form. Every message is a field error code,
 * translated as `fieldErrors.<code>`. `today` is the Bangkok date key.
 */
export function searchFormSchema(today: string) {
  return z
    .object({
      from: z.string(),
      to: z.string(),
      date: z.string(),
      tripType: z.enum(["one-way", "round"]).optional(),
      returnDate: z.string().optional(),
    })
    .superRefine((value, ctx) => {
      if (value.from === "") ctx.addIssue({ code: "custom", path: ["from"], message: "REQUIRED" });
      if (value.to === "") ctx.addIssue({ code: "custom", path: ["to"], message: "REQUIRED" });
      else if (value.to === value.from) {
        ctx.addIssue({ code: "custom", path: ["to"], message: "SAME_AS_ORIGIN" });
      }
      if (value.date === "") ctx.addIssue({ code: "custom", path: ["date"], message: "REQUIRED" });
      else if (!isDateKey(value.date)) {
        ctx.addIssue({ code: "custom", path: ["date"], message: "INVALID_VALUE" });
      } else if (value.date < today) {
        ctx.addIssue({ code: "custom", path: ["date"], message: "DATE_IN_PAST" });
      }
      if (value.tripType !== "round") return;
      const back = value.returnDate ?? "";
      if (back === "") {
        ctx.addIssue({ code: "custom", path: ["returnDate"], message: "REQUIRED" });
      } else if (!isDateKey(back)) {
        ctx.addIssue({ code: "custom", path: ["returnDate"], message: "INVALID_VALUE" });
      } else if (isDateKey(value.date) && back < value.date) {
        ctx.addIssue({ code: "custom", path: ["returnDate"], message: "RETURN_BEFORE_DEPART" });
      }
    });
}

/**
 * The return date to prefill when the return field is empty: the day after
 * the departure date (or after today when the departure date is not valid).
 */
export function defaultReturnDate(date: string, today: string): string {
  return addDays(isDateKey(date) ? date : today, 1);
}

/**
 * The return date after the departure date changes from `prevDate` to
 * `nextDate`, or null to leave it alone. An empty return, or one still at the
 * prefilled day after the old departure, follows the new departure; a return
 * the user picked is kept (the form reports a conflict on submit).
 */
export function followReturnDate(
  prevDate: string,
  nextDate: string,
  returnDate: string,
  today: string,
): string | null {
  if (returnDate !== "" && returnDate !== defaultReturnDate(prevDate, today)) return null;
  return defaultReturnDate(nextDate, today);
}

/**
 * True when a return-date error says "before departure" but the departure
 * date just chosen no longer comes after the return date, so the error is
 * stale and goes.
 */
export function returnErrorResolved(
  date: string,
  returnDate: string,
  returnError: string | undefined,
): boolean {
  return (
    returnError === "RETURN_BEFORE_DEPART" &&
    isDateKey(date) &&
    isDateKey(returnDate) &&
    returnDate >= date
  );
}

/**
 * Reads the results url. `criteria` is whatever the url carries (to prefill
 * the form); `complete` is set only when it would pass the form's own rules.
 * A legacy `pax` param is ignored, so old links still work. `return` makes it
 * a round trip; `out` (the chosen outbound trip) counts only with a `return`.
 */
export function parseSearchParams(
  params: URLSearchParams,
  today: string,
): { criteria: Partial<SearchCriteria>; complete: SearchCriteria | null; outId: string | null } {
  const criteria: Partial<SearchCriteria> = {};
  for (const key of ["from", "to", "date"] as const) {
    const value = params.get(key);
    if (value) criteria[key] = value;
  }
  const returnDate = params.get("return");
  if (returnDate) criteria.returnDate = returnDate;
  const candidate: TripQuery = {
    from: criteria.from ?? "",
    to: criteria.to ?? "",
    date: criteria.date ?? "",
  };
  const parsed = searchFormSchema(today).safeParse({
    ...candidate,
    tripType: returnDate ? "round" : "one-way",
    returnDate: returnDate ?? "",
  });
  const complete: SearchCriteria | null = parsed.success
    ? returnDate
      ? { ...candidate, returnDate }
      : candidate
    : null;
  const out = params.get("out");
  return { criteria, complete, outId: returnDate && out ? out : null };
}

/**
 * `params.toString()` with the commas of list params (`time=morning,evening`)
 * left readable; `URLSearchParams` would write them as `%2C`.
 */
export function queryString(params: URLSearchParams): string {
  return params.toString().replaceAll("%2C", ",");
}

export function toSearchUrl(c: SearchCriteria, outId?: string | null): string {
  const params = new URLSearchParams({ from: c.from, to: c.to, date: c.date });
  if (c.returnDate) {
    params.set("return", c.returnDate);
    if (outId) params.set("out", outId);
  }
  return `/trips?${params.toString()}`;
}

/**
 * The current results url with the chosen outbound set (or removed with null),
 * keeping every other param, filters and sort included. The search form uses
 * `toSearchUrl` instead, so a new search clears the filters.
 */
export function withOut(params: URLSearchParams, outId: string | null): string {
  const next = new URLSearchParams(params);
  if (outId) next.set("out", outId);
  else next.delete("out");
  return `/trips?${queryString(next)}`;
}
