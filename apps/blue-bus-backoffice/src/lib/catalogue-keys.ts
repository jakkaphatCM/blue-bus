import type { CatalogueQuery } from "./catalogue-query";

// Query keys of the station and route features. They live here because a route
// write refreshes the stations (route counts) and a station write the routes
// (labels, usability), and features cannot import each other.

export const stationKeys = {
  all: ["stations"] as const,
  lists: () => [...stationKeys.all, "list"] as const,
  list: (query: CatalogueQuery) => [...stationKeys.lists(), query] as const,
  details: () => [...stationKeys.all, "detail"] as const,
  detail: (id: string) => [...stationKeys.details(), id] as const,
};

export const routeKeys = {
  all: ["routes"] as const,
  lists: () => [...routeKeys.all, "list"] as const,
  /** No query: every route of both statuses (the route form's duplicate check). */
  list: (query?: CatalogueQuery) => [...routeKeys.lists(), query ?? "all"] as const,
  details: () => [...routeKeys.all, "detail"] as const,
  detail: (id: string) => [...routeKeys.details(), id] as const,
};
