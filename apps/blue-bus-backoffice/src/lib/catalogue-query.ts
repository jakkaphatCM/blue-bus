// The list query shared by the station, route and bus pages (tabs + search, plus the bus type).

export type CatalogueStatus = "active" | "inactive";

/** Tab totals of an Admin catalogue list: `q` applies, `status` does not. */
export interface CatalogueCounts {
  active: number;
  inactive: number;
}

/** The bus list's type filter; absent means every type. */
export type CatalogueBusType = "standard" | "vip";

export interface CatalogueQuery {
  q: string;
  status: CatalogueStatus;
  /** Bus list only. */
  type?: CatalogueBusType;
}

/** The API caps `q` at 100 code points (`TOO_LONG`). */
export const CATALOGUE_QUERY_MAX = 100;

function cut(text: string, max: number): string {
  const chars = Array.from(text);
  return chars.length > max ? chars.slice(0, max).join("").trimEnd() : text;
}

/**
 * Reads the page's `?q=&status=&type=`: `q` trimmed and cut to 100 characters,
 * status active unless `inactive`, and `type` only when it names a bus type.
 */
export function parseCatalogueQuery(raw: {
  q?: string;
  status?: string;
  type?: string;
}): CatalogueQuery {
  const query: CatalogueQuery = {
    q: cut((raw.q ?? "").trim(), CATALOGUE_QUERY_MAX),
    status: raw.status === "inactive" ? "inactive" : "active",
  };
  if (raw.type === "standard" || raw.type === "vip") query.type = raw.type;
  return query;
}

/** The list URL for a query, leaving out the defaults (`status=active`, an empty `q`, no type). */
export function catalogueQueryHref(base: string, query: CatalogueQuery): string {
  const params = new URLSearchParams();
  const q = query.q.trim();
  if (q) params.set("q", q);
  if (query.status !== "active") params.set("status", query.status);
  if (query.type) params.set("type", query.type);
  const search = params.toString();
  return search ? `${base}?${search}` : base;
}
