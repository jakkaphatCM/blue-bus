import { z } from "zod";
import type { DropdownOption } from "@/components/dropdown";
import type { ApiError } from "@/lib/api-error";
import type { CatalogueStatus } from "@/lib/catalogue-query";
import type { Locale } from "@/lib/format-date";
import {
  compareShown,
  provinceName,
  stationLabel,
  stationName,
  type StationNameParts,
  type StationRef,
} from "@/lib/station-label";

interface Pair {
  id: string;
  origin: { id: string };
  destination: { id: string };
}

export interface RouteFormState {
  /** Origin and destination are the same station (`SAME_AS_ORIGIN`). */
  sameStation: boolean;
  /** The pair already exists, in any status (`ROUTE_EXISTS`). */
  exists: boolean;
  /** The opposite direction exists: "มีขากลับแล้ว" replaces "สร้างขากลับด้วย". */
  reverseExists: boolean;
}

const NONE: RouteFormState = { sameStation: false, exists: false, reverseExists: false };

/**
 * The client-side hints of the route form. Nothing is flagged until both
 * pickers hold a station from `stations`. `routes` is every route of both
 * statuses; `selfId` is the route being edited, which never counts against itself.
 */
export function routeFormState(
  stations: readonly { id: string }[],
  originId: string | null,
  destinationId: string | null,
  routes: readonly Pair[],
  selfId?: string,
): RouteFormState {
  if (!originId || !destinationId) return NONE;
  const known = new Set(stations.map((s) => s.id));
  if (!known.has(originId) || !known.has(destinationId)) return NONE;
  if (originId === destinationId) return { ...NONE, sameStation: true };
  const others = routes.filter((r) => r.id !== selfId);
  const has = (from: string, to: string) =>
    others.some((r) => r.origin.id === from && r.destination.id === to);
  return {
    sameStation: false,
    exists: has(originId, destinationId),
    reverseExists: has(destinationId, originId),
  };
}

/** A picker entry: `current` marks a route end kept although it is inactive. */
export type PickerStation = StationRef & {
  status: CatalogueStatus;
  activeRouteCount: number;
  current?: boolean;
};

/**
 * The edit dialog's stations: the active list plus each current end of the
 * route missing from it (it is inactive), flagged `current`, so its picker
 * is not blank and `routeFormState` still sees it.
 */
export function withCurrentEnds(
  stations: readonly PickerStation[],
  ends: readonly StationRef[],
): PickerStation[] {
  const known = new Set(stations.map((s) => s.id));
  const missing: PickerStation[] = ends
    .filter((end, i) => !known.has(end.id) && ends.findIndex((e) => e.id === end.id) === i)
    .map((end) => ({ ...end, status: "inactive", activeRouteCount: 0, current: true }));
  return missing.length === 0 ? [...stations] : [...stations, ...missing];
}

/**
 * The station pickers: active stations (plus a `current` inactive end, its
 * label followed by `inactiveSuffix`), by province then name, grouped by province.
 */
export function stationOptions(
  stations: readonly (StationNameParts & { status?: string; current?: boolean })[],
  locale: Locale,
  inactiveSuffix = "",
): DropdownOption[] {
  return stations
    .filter((s) => s.status === undefined || s.status === "active" || s.current)
    .sort(
      (a, b) =>
        compareShown(provinceName(a, locale), provinceName(b, locale), locale) ||
        compareShown(stationName(a, locale), stationName(b, locale), locale),
    )
    .map((s) => ({
      value: s.id,
      label:
        s.current && s.status !== "active" && inactiveSuffix
          ? `${stationLabel(s, locale)} ${inactiveSuffix}`
          : stationLabel(s, locale),
      group: provinceName(s, locale),
    }));
}

export const ROUTE_FIELDS = ["originId", "destinationId"] as const;
export type RouteField = (typeof ROUTE_FIELDS)[number];

/** Both pickers are required; the client-side hints (`routeFormState`) add the rest. */
export const routeFormSchema = z.object({
  originId: z.string().min(1, "REQUIRED"),
  destinationId: z.string().min(1, "REQUIRED"),
});
export type RouteFormValues = z.infer<typeof routeFormSchema>;

export interface RouteSubmitErrors {
  /** `fieldErrors.*` code per picker. */
  fields: Partial<Record<RouteField, string>>;
  /** Top-level API code for the dialog's alert, or null when every error has a picker. */
  rootCode: string | null;
}

/** Where a failed save lands: under its picker (`ROUTE_EXISTS`, `SAME_AS_ORIGIN`, …), else in the alert. */
export function routeSubmitErrors(error: ApiError): RouteSubmitErrors {
  const fields: Partial<Record<RouteField, string>> = {};
  let allShown = error.fields.length > 0;
  for (const { field, code } of error.fields) {
    const target = ROUTE_FIELDS.find((name) => name === field);
    if (target) fields[target] = code;
    else allShown = false;
  }
  return { fields, rootCode: allShown ? null : error.code };
}

/** The timetable opened at the route's origin province (the page reads `?province=`). */
export function schedulesHref(originProvince: string): string {
  return `/admin/schedules?${new URLSearchParams({ province: originProvince }).toString()}`;
}

/** The route's page. */
export function routeHref(id: string): string {
  return `/admin/routes/${id}`;
}

/** The destination's hint from the client-side checks, after any server or schema error. */
export function destinationHint(
  error: string | undefined,
  state: { sameStation: boolean; exists: boolean },
): string | undefined {
  if (error) return error;
  if (state.sameStation) return "SAME_AS_ORIGIN";
  if (state.exists) return "ROUTE_EXISTS";
  return undefined;
}
