// Mirrors apps/blue-bus-api responseForm/catalogue_admin.go (routes) and requestForm/catalogue_admin.go.
import type { CatalogueCounts, CatalogueStatus } from "@/lib/catalogue-query";
import type { StationRef } from "@/lib/station-label";

export type { CatalogueCounts, CatalogueQuery, CatalogueStatus } from "@/lib/catalogue-query";
export type { StationRef };

/** `usable` also needs both stations active. */
export interface AdminRoute {
  id: string;
  origin: StationRef;
  destination: StationRef;
  status: CatalogueStatus;
  usable: boolean;
}

/** A route in `GET /admin/routes`. */
export interface RouteListItem extends AdminRoute {
  hasReverse: boolean;
  activeScheduleCount: number;
  upcomingTripCount: number;
}

export interface RouteList {
  items: RouteListItem[];
  counts: CatalogueCounts;
}

/** An active station for the route pickers (from `GET /admin/stations?status=active`). */
export interface RouteStationOption extends StationRef {
  status: CatalogueStatus;
  activeRouteCount: number;
}

export interface RouteStationList {
  items: RouteStationOption[];
  counts: CatalogueCounts;
}

export interface RouteReverse {
  id: string;
  status: CatalogueStatus;
}

/** An active slot on the route. */
export interface RouteScheduleUsage {
  id: string;
  /** "HH:MM", Asia/Bangkok. */
  departureTime: string;
  /** ISO weekdays, 1 (Monday) to 7. */
  weekdays: number[];
  busPlate: string;
}

/** An upcoming trip on the route; `booked` counts its booked seats. */
export interface RouteUpcomingTrip {
  id: string;
  departureAt: string;
  booked: number;
}

export type RouteDeactivateReason = "has_active_schedules" | "has_upcoming_trips";
export type RouteHistoryReason = "has_trips" | "has_schedules";

/** Lists every active slot and upcoming trip that blocks a deactivation (unpaged). */
export interface RouteDeactivateVerdict {
  allowed: boolean;
  reason: RouteDeactivateReason | null;
  activeSchedules: RouteScheduleUsage[];
  upcomingTrips: RouteUpcomingTrip[];
}

/** Also the rule for a station change (`stationsEditable`). */
export interface RouteDeleteVerdict {
  allowed: boolean;
  reason: RouteHistoryReason | null;
  tripCount: number;
  scheduleCount: number;
}

/** `GET /admin/routes/:id`, also returned by the station change, activate and deactivate. */
export interface RouteDetail extends AdminRoute {
  reverse: RouteReverse | null;
  stationsEditable: boolean;
  deactivate: RouteDeactivateVerdict;
  delete: RouteDeleteVerdict;
}

/** `POST /admin/routes`: `reverse.created` is false when the reverse already existed. */
export interface RouteCreated extends Omit<RouteDetail, "reverse"> {
  reverse: (RouteReverse & { created: boolean }) | null;
}

export interface CreateRouteInput {
  originId: string;
  destinationId: string;
  createReverse: boolean;
}

export interface UpdateRouteStationsInput {
  originId: string;
  destinationId: string;
}
