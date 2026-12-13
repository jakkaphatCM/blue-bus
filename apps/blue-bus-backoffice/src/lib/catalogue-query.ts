// The list query shared by the station and route pages (tabs + search).

export type CatalogueStatus = "active" | "inactive";

/** Tab totals of an Admin catalogue list: `q` applies, `status` does not. */
export interface CatalogueCounts {
  active: number;
  inactive: number;
}

export interface CatalogueQuery {
  q: string;
  status: CatalogueStatus;
}

/** The API caps `q` at 100 code points (`TOO_LONG`). */
export const CATALOGUE_QUERY_MAX = 100;

function cut(text: string, max: number): string {
  const chars = Array.from(text);
  return chars.length > max ? chars.slice(0, max).join("").trimEnd() : text;
}

/** Reads the page's `?q=&status=`: `q` trimmed and cut to 100 characters, status active unless `inactive`. */
export function parseCatalogueQuery(raw: { q?: string; status?: string }): CatalogueQuery {
  return {
    q: cut((raw.q ?? "").trim(), CATALOGUE_QUERY_MAX),
    status: raw.status === "inactive" ? "inactive" : "active",
  };
}

/** The list URL for a query, leaving out the defaults (`status=active`, an empty `q`). */
export function catalogueQueryHref(base: string, query: CatalogueQuery): string {
  const params = new URLSearchParams();
  const q = query.q.trim();
  if (q) params.set("q", q);
  if (query.status !== "active") params.set("status", query.status);
  const search = params.toString();
  return search ? `${base}?${search}` : base;
}
