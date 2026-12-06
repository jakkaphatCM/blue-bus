// Mirrors apps/blue-bus-api responseForm/trip_admin.go and requestForm/trip_admin.go.
import type { StationRef } from "@/lib/station-label";
import type { Pagination } from "@/types/api";

export type { StationRef };

export type BusType = "standard" | "vip";
export type BusStatus = "active" | "inactive";
export type TripStatus = "scheduled" | "departed" | "completed" | "cancelled";
export type GapReason = "bus_busy" | "bus_inactive" | "route_inactive" | "pending";
export type OutdatedReason = "bus" | "time" | "price" | "weekday" | "inactive";

/** A route as the schedule carries it: `active` is the route and both stations. */
export interface RouteRef {
  id: string;
  origin: StationRef;
  destination: StationRef;
  active: boolean;
}

/** A route in `GET /admin/routes`: `usable` also needs both stations active. */
export interface AdminRoute {
  id: string;
  origin: StationRef;
  destination: StationRef;
  status: "active" | "inactive";
  usable: boolean;
}

export interface BusRef {
  id: string;
  plate: string;
  type: BusType;
  capacity: number;
  status: BusStatus;
}

export interface Gap {
  /** YYYY-MM-DD, Asia/Bangkok. */
  date: string;
  reason: GapReason;
}

export interface OutdatedTrip {
  date: string;
  tripId: string;
  reasons: OutdatedReason[];
}

export interface Schedule {
  id: string;
  route: RouteRef;
  departureTime: string;
  arrivalTime: string;
  durationMinutes: number;
  arrivesNextDay: boolean;
  /** ISO weekdays, 1 = Monday to 7 = Sunday. */
  weekdays: number[];
  tripsPerWeek: number;
  bus: BusRef;
  price: string;
  active: boolean;
  gaps: Gap[];
  outdatedTrips: OutdatedTrip[];
}

export interface KeptTrip {
  tripId: string;
  date: string;
  departureAt: string;
  seatsSold: number;
  reasons: OutdatedReason[];
}

export interface UnassignedStaff {
  date: string;
  tripId: string;
  staffName: string;
}

/** What a slot write did to the slot's trips. */
export interface SyncReport {
  created: number;
  removed: number;
  repriced: number;
  kept: KeptTrip[];
  skipped: Gap[];
  unassigned: UnassignedStaff[];
}

export interface ScheduleSync {
  schedule: Schedule;
  sync: SyncReport;
}

export interface SlotConflict {
  scheduleId: string;
  route: RouteRef;
  departureTime: string;
  arrivalTime: string;
  weekdays: number[];
}

export interface TripConflict {
  tripId: string;
  route: RouteRef;
  departureAt: string;
  arrivalAt: string;
}

/** `slotConflicts` is set in slot mode, `tripConflicts` in trip mode, null otherwise. */
export interface AdminBus {
  id: string;
  plate: string;
  type: BusType;
  layout: "2-2" | "2-1";
  capacity: number;
  status: BusStatus;
  slotConflicts: SlotConflict[] | null;
  tripConflicts: TripConflict[] | null;
}

export interface BusSlot {
  id: string;
  route: RouteRef;
  departureTime: string;
  durationMinutes: number;
  weekdays: number[];
  active: boolean;
}

export interface BusUsage {
  bus: AdminBus;
  slots: BusSlot[];
  /** Active slots only. */
  tripsPerWeek: number;
}

export type NotAssignableReason = "cancelled" | "completed" | "past";

/** A trip in `GET /admin/trips` and the item of `POST /admin/trips`. */
export interface AdminTrip {
  id: string;
  departureAt: string;
  arrivalAt: string;
  status: TripStatus;
  origin: StationRef;
  destination: StationRef;
  busPlate: string;
  assignable: boolean;
  notAssignableReason: NotAssignableReason | null;
  assigned: boolean;
  coveredByHomeStation: boolean;
  routeId: string;
  price: string;
  bookingOpen: boolean;
  seatsSold: number;
  capacity: number;
  /** null for a one-off trip. */
  scheduleId: string | null;
}

/** Body of POST and PUT `/admin/schedules`. */
export interface ScheduleInput {
  /** Required on POST; on PUT it may be left out. */
  routeId?: string;
  departureTime: string;
  durationMinutes: number;
  weekdays: number[];
  busId: string;
  price: string;
  active: boolean;
}

/** Body of POST `/admin/trips` (RFC 3339 instants). */
export interface CreateTripInput {
  routeId: string;
  busId: string;
  departureAt: string;
  arrivalAt: string;
  price: string;
}

/** Slot-mode availability probe of `GET /admin/buses`. */
export interface SlotProbe {
  departureTime: string;
  durationMinutes: number;
  weekdays: number[];
  excludeScheduleId?: string;
}

/** Trip-mode availability probe of `GET /admin/buses`. */
export interface TripProbe {
  departureAt: string;
  arrivalAt: string;
}

export interface TripFilters {
  /** YYYY-MM-DD, Asia/Bangkok. Required by the API. */
  date: string;
  originProvince?: string;
  routeId?: string;
  status?: TripStatus;
  staffId?: string;
  /** 1-based; the API pages only when this is set. */
  page?: number;
  perPage?: number;
}

/** One page of the admin trip list. */
export interface TripPage {
  items: AdminTrip[];
  pagination: Pagination;
}

/** `fields[0].params` of a SCHEDULE_BUS_CONFLICT field error. */
export interface ScheduleBusConflictParams {
  scheduleId: string;
  origin: StationRef;
  destination: StationRef;
  departureTime: string;
  arrivalTime: string;
  weekdays: number[];
}
