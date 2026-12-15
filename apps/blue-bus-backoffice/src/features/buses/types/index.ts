// Mirrors apps/blue-bus-api responseForm/catalogue_admin.go (bus detail), responseForm/trip_admin.go
// (the list row) and requestForm/catalogue_admin.go.
import type { CatalogueCounts, CatalogueQuery, CatalogueStatus } from "@/lib/catalogue-query";
import type { StationRef } from "@/lib/station-label";

export type { CatalogueCounts, CatalogueQuery, CatalogueStatus } from "@/lib/catalogue-query";
export type { StationRef };

export type BusType = "standard" | "vip";
export type BusLayout = "2-2" | "2-1";

/** A bus in `GET /admin/buses`. */
export interface BusListItem {
  id: string;
  plate: string;
  type: BusType;
  layout: BusLayout;
  rowCount: number;
  capacity: number;
  status: CatalogueStatus;
  activeScheduleCount: number;
  upcomingTripCount: number;
}

export interface BusList {
  items: BusListItem[];
  counts: CatalogueCounts;
}

export interface BusSeat {
  seatNo: string;
  row: number;
  col: number;
}

/** An active slot that uses the bus. */
export interface BusActiveSchedule {
  id: string;
  /** "HH:MM", Asia/Bangkok. */
  departureTime: string;
  /** ISO weekdays, 1 (Monday) to 7. */
  weekdays: number[];
  origin: StationRef;
  destination: StationRef;
}

/** An upcoming trip of the bus; `movable` means trip edit would accept a bus change now. */
export interface BusUpcomingTrip {
  id: string;
  departureAt: string;
  origin: StationRef;
  destination: StationRef;
  booked: number;
  movable: boolean;
}

export interface BusLayoutVerdict {
  allowed: boolean;
  reason: "has_trips" | null;
  tripCount: number;
}

export interface BusDeleteVerdict {
  allowed: boolean;
  reason: "has_trips" | "has_schedules" | null;
  tripCount: number;
  scheduleCount: number;
}

export interface BusImage {
  id: string;
  url: string;
  position: number;
}

/** A presigned storage upload from `POST /admin/buses/:busId/images/uploads`. */
export interface BusImageUpload {
  uploadId: string;
  url: string;
  method: "PUT";
  headers: Record<string, string>;
  expiresAt: string;
}

export interface BusDetail {
  id: string;
  plate: string;
  type: BusType;
  layout: BusLayout;
  rowCount: number;
  capacity: number;
  status: CatalogueStatus;
  seats: BusSeat[];
  activeSchedules: BusActiveSchedule[];
  upcomingTrips: BusUpcomingTrip[];
  layoutVerdict: BusLayoutVerdict;
  delete: BusDeleteVerdict;
  images: BusImage[];
  showImages: boolean;
}

export interface BusInput {
  plate: string;
  type: BusType;
  layout: BusLayout;
  rowCount: number;
}

/** An absent field is kept. */
export type BusPatch = Partial<BusInput> & { showImages?: boolean };

export type BusListQuery = CatalogueQuery & { type?: BusType };
