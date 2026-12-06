import type { Locale } from "@/lib/format-date";
import { routeLabel, stationLabel } from "@/lib/station-label";
import type { PickerTrip, StaffMember, StationOption } from "../types";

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
