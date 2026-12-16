// Mirrors apps/blue-bus-api responseForm/catalogue_admin.go (stations) and requestForm/catalogue_admin.go.
import type { CatalogueCounts, CatalogueStatus } from "@/lib/catalogue-query";
import type { StationRef } from "@/lib/station-label";

export type { CatalogueCounts, CatalogueQuery, CatalogueStatus } from "@/lib/catalogue-query";
export type { StationRef };

/** A station in `GET /admin/stations`; `activeRouteCount` counts active routes using it either way. */
export interface AdminStation {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
  provinceEn: string | null;
  address: string;
  status: CatalogueStatus;
  activeRouteCount: number;
}

export interface StationList {
  items: AdminStation[];
  counts: CatalogueCounts;
}

/** A route through the station (any status). */
export interface StationRoute {
  id: string;
  origin: StationRef;
  destination: StationRef;
  status: CatalogueStatus;
  usable: boolean;
}

export type StationDeactivateReason = "has_active_routes";
export type StationDeleteReason = "has_routes" | "home_station";

export interface StationDeactivateVerdict {
  allowed: boolean;
  reason: StationDeactivateReason | null;
  activeRouteCount: number;
}

export interface StationDeleteVerdict {
  allowed: boolean;
  reason: StationDeleteReason | null;
  routeCount: number;
  /** Staff with this station as a home station. */
  homeStaff: { id: string; name: string }[];
}

/** `GET /admin/stations/:id`, also returned by update, activate and deactivate. */
export interface StationDetail extends AdminStation {
  routes: StationRoute[];
  deactivate: StationDeactivateVerdict;
  delete: StationDeleteVerdict;
}

export interface CreateStationInput {
  nameTh: string;
  nameEn?: string;
  province: string;
  address: string;
}

/** An absent field is kept; `nameEn: null` clears the English name. */
export interface UpdateStationInput {
  nameTh?: string;
  nameEn?: string | null;
  province?: string;
  address?: string;
}
