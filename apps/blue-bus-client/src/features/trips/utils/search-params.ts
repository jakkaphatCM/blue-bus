import { z } from "zod";
import { isDateKey } from "@/lib/bangkok-time";

export interface TripQuery {
  from: string;
  to: string;
  date: string;
}

/**
 * What the search form submits. The passenger count is not part of it: it is
 * the number of seats picked on the seat map.
 */
export type SearchCriteria = TripQuery;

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
 * A legacy `pax` param is ignored, so old links still work.
 */
export function parseSearchParams(
  params: URLSearchParams,
  today: string,
): { criteria: Partial<SearchCriteria>; complete: SearchCriteria | null } {
  const criteria: Partial<SearchCriteria> = {};
  for (const key of ["from", "to", "date"] as const) {
    const value = params.get(key);
    if (value) criteria[key] = value;
  }
  const candidate = {
    from: criteria.from ?? "",
    to: criteria.to ?? "",
    date: criteria.date ?? "",
  };
  const complete = searchFormSchema(today).safeParse(candidate).success ? candidate : null;
  return { criteria, complete };
}

export function toSearchUrl(c: SearchCriteria): string {
  const params = new URLSearchParams({ from: c.from, to: c.to, date: c.date });
  return `/trips?${params.toString()}`;
}
