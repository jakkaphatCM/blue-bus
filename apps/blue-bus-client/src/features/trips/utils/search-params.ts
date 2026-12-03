import { z } from "zod";
import { isDateKey } from "@/lib/bangkok-time";

export interface TripQuery {
  from: string;
  to: string;
  date: string;
}

export interface SearchCriteria extends TripQuery {
  pax: number;
}

export const MIN_PAX = 1;
export const MAX_PAX = 6;

function clampPax(raw: string | null): number {
  const n = Number.parseInt(raw ?? "", 10);
  if (Number.isNaN(n)) return MIN_PAX;
  return Math.min(MAX_PAX, Math.max(MIN_PAX, n));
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
      pax: z.number().int().min(MIN_PAX).max(MAX_PAX),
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
    });
}

/**
 * Reads the results url. `criteria` is whatever the url carries (to prefill
 * the form); `complete` is set only when it would pass the form's own rules.
 */
export function parseSearchParams(
  params: URLSearchParams,
  today: string,
): { criteria: Partial<SearchCriteria>; complete: SearchCriteria | null } {
  const criteria: Partial<SearchCriteria> = { pax: clampPax(params.get("pax")) };
  for (const key of ["from", "to", "date"] as const) {
    const value = params.get(key);
    if (value) criteria[key] = value;
  }
  const candidate = {
    from: criteria.from ?? "",
    to: criteria.to ?? "",
    date: criteria.date ?? "",
    pax: criteria.pax ?? MIN_PAX,
  };
  const complete = searchFormSchema(today).safeParse(candidate).success ? candidate : null;
  return { criteria, complete };
}

export function toSearchUrl(c: SearchCriteria): string {
  const params = new URLSearchParams({ from: c.from, to: c.to, date: c.date, pax: String(c.pax) });
  return `/trips?${params.toString()}`;
}
