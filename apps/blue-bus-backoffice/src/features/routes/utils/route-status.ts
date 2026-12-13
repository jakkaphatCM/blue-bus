import type { ApiError } from "@/lib/api-error";
import { catalogueBlockReason } from "@/lib/catalogue-block";
import type { StationRef } from "@/lib/station-label";
import type { RouteDetail, RouteScheduleUsage } from "../types";
import { weekdaysLabel, type Translate } from "./weekdays";

/** The `{count}` of a refusal sentence, read from the route's verdicts. */
export function blockCount(route: RouteDetail, reason: string | null): number {
  switch (reason) {
    case "has_active_schedules":
      return route.deactivate.activeSchedules.length;
    case "has_upcoming_trips":
      return route.deactivate.upcomingTrips.length;
    case "has_trips":
      return route.delete.tripCount;
    case "has_schedules":
      return route.delete.scheduleCount;
    default:
      return 0;
  }
}

/** "08:00 · ทุกวัน · 11-1101": a slot that blocks the deactivation. */
export function scheduleLine(slot: RouteScheduleUsage, t: Translate): string {
  return `${slot.departureTime} · ${weekdaysLabel(slot.weekdays, t)} · ${slot.busPlate}`;
}

/** What a refused route write says. */
export type RouteRefusal =
  /** A catalogue block: its reason, counted on the (refetched) route. */
  | { kind: "block"; reason: string; count: number }
  /** `ROUTE_STATION_INACTIVE`, naming the end the field points at. */
  | { kind: "stationInactive"; end: "origin" | "destination"; station: StationRef }
  /** Any other code; `refreshed` adds "ข้อมูลอัปเดตแล้ว" after a 404/409 (the hooks refetched). */
  | { kind: "code"; code: string; refreshed: boolean };

const STATION_INACTIVE = "ROUTE_STATION_INACTIVE";

/**
 * Reads a refused deactivate, activate or delete. An inactive station is the
 * station's state, not stale data on this page, so it gets no refresh note.
 */
export function routeRefusal(error: ApiError, route: RouteDetail): RouteRefusal {
  const reason = catalogueBlockReason(error);
  if (reason) return { kind: "block", reason, count: blockCount(route, reason) };
  if (error.code === STATION_INACTIVE) {
    const field = error.fields[0]?.field;
    if (field === "originId")
      return { kind: "stationInactive", end: "origin", station: route.origin };
    if (field === "destinationId") {
      return { kind: "stationInactive", end: "destination", station: route.destination };
    }
    return { kind: "code", code: error.code, refreshed: false };
  }
  return {
    kind: "code",
    code: error.code,
    refreshed: error.status === 404 || error.status === 409,
  };
}
