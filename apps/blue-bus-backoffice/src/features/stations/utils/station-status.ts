import { errorMessageKey } from "@/features/auth";
import type { ApiError } from "@/lib/api-error";
import { blockReasonKey, catalogueBlockReason } from "@/lib/catalogue-block";
import { catalogueQueryHref } from "@/lib/catalogue-query";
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

/**
 * A refused station write in words: a catalogue block names its reason (key
 * `catalogue.blockReason.*`, counted on the station as refetched after the
 * refusal); anything else is its translated code, plus "the page was updated"
 * for a 404 or 409 (the hooks have refetched by then).
 */
export type RefusalText =
  | { kind: "reason"; key: string; count: number }
  | { kind: "code"; key: string; refreshed: boolean };

export function refusalText(error: ApiError, station: StationDetail): RefusalText {
  const reason = catalogueBlockReason(error);
  if (reason)
    return { kind: "reason", key: blockReasonKey(reason), count: blockCount(station, reason) };
  return {
    kind: "code",
    key: errorMessageKey(error.code),
    refreshed: error.status === 404 || error.status === 409,
  };
}

/** The route list searched for the station's Thai name (`?q=`). */
export function stationRoutesHref(station: { nameTh: string }): string {
  return catalogueQueryHref("/admin/routes", { q: station.nameTh, status: "active" });
}
