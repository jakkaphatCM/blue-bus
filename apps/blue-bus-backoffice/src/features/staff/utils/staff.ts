import type { ApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { compareShown, provinceLabels, routeLabel, stationLabel } from "@/lib/station-label";
import type { NotAssignableReason, PickerTrip, StaffMember, StationOption } from "../types";

export type PickerRowState = "assign" | "assigned" | "covered" | "unavailable";

/** What the picker row offers: assigned wins over covered, covered over unavailable. */
export function pickerRowState(t: PickerTrip): PickerRowState {
  if (t.assigned) return "assigned";
  if (t.coveredByHomeStation) return "covered";
  if (!t.assignable) return "unavailable";
  return "assign";
}

function normalize(query: string): string {
  return query.trim().toLowerCase();
}

/** Trips whose origin or destination label contains the query (case-insensitive). */
export function filterTrips(
  trips: PickerTrip[],
  query: string,
  locale: Locale = "th",
): PickerTrip[] {
  const q = normalize(query);
  if (!q) return trips;
  return trips.filter((t) => routeLabel(t.origin, t.destination, locale).toLowerCase().includes(q));
}

/** The origin or destination provinces (Thai values) of these trips, each once, in shown-name order. */
export function tripProvinces(
  trips: PickerTrip[],
  side: "origin" | "destination",
  locale: Locale = "th",
): string[] {
  const labels = provinceLabels(
    trips.map((t) => t[side]),
    locale,
  );
  return [...labels.keys()].sort((a, b) =>
    compareShown(labels.get(a) ?? a, labels.get(b) ?? b, locale),
  );
}

/** Trips leaving `origin` and arriving in `destination` (provinces); an empty side keeps all. */
export function filterTripsByProvince(
  trips: PickerTrip[],
  origin: string | undefined,
  destination: string | undefined,
): PickerTrip[] {
  return trips.filter(
    (t) =>
      (!origin || t.origin.province === origin) &&
      (!destination || t.destination.province === destination),
  );
}

export function filterStations(
  options: StationOption[],
  query: string,
  locale: Locale = "th",
): StationOption[] {
  const q = normalize(query);
  if (!q) return options;
  return options.filter((s) => stationLabel(s, locale).toLowerCase().includes(q));
}

/** "all" for a supervisor, "none" for a checker without stations, else the labels. */
export function homeStationSummary(
  member: Pick<StaffMember, "preset" | "homeStations">,
  locale: Locale = "th",
): "all" | "none" | string[] {
  if (member.preset === "supervisor") return "all";
  if (member.homeStations.length === 0) return "none";
  return member.homeStations.map((h) => stationLabel(h.station, locale));
}

/** `YYYY-MM-DD` of `now` in Asia/Bangkok. */
export function todayInBangkok(now: Date): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Bangkok",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(now);
}

/**
 * How a failed write reads in the UI: a trip that is no longer assignable names
 * its reason; anything else is the translated code. A 404/409 means the data
 * changed under us, so the (already refetched) list counts as updated.
 */
export type WriteErrorView =
  | { kind: "notAssignable"; reason: NotAssignableReason }
  | { kind: "code"; code: string; refreshed: boolean };

const REASONS: readonly NotAssignableReason[] = ["cancelled", "completed", "past"];

export function writeErrorView(error: ApiError): WriteErrorView {
  if (error.code === "TRIP_NOT_ASSIGNABLE") {
    const reason = error.fields[0]?.params?.reason;
    const known = REASONS.find((r) => r === reason);
    if (known) return { kind: "notAssignable", reason: known };
  }
  return {
    kind: "code",
    code: error.code,
    refreshed: error.status === 404 || error.status === 409,
  };
}
