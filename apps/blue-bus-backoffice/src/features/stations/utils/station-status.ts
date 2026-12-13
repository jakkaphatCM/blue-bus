import type { StationDetail, StationRoute } from "../types";

/** The `{count}` of a refusal sentence, read from the station's verdicts. */
export function blockCount(station: StationDetail, reason: string | null): number {
  switch (reason) {
    case "has_active_routes":
      return station.deactivate.activeRouteCount;
    case "has_routes":
      return station.delete.routeCount;
    case "home_station":
      return station.delete.homeStaff.length;
    default:
      return 0;
  }
}

/** Every route through the station, the active ones first (the API's order kept otherwise). */
export function routesActiveFirst(routes: readonly StationRoute[]): StationRoute[] {
  return [
    ...routes.filter((r) => r.status === "active"),
    ...routes.filter((r) => r.status !== "active"),
  ];
}
