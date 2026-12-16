import { compareShown, provinceLabels } from "@/lib/station-label";
import type { StaffTripView } from "../types";

/** The origin provinces (Thai values) of the trips, each once, in shown-name order. */
export function originProvinces(
  trips: readonly StaffTripView[],
  locale: "th" | "en" = "th",
): string[] {
  const labels = provinceLabels(
    trips.map((t) => t.origin),
    locale,
  );
  return [...labels.keys()].sort((a, b) =>
    compareShown(labels.get(a) ?? a, labels.get(b) ?? b, locale),
  );
}

/**
 * The backoffice cannot read a staff member's preset, so the filter shows when it has
 * something to choose: today's list spans two origin provinces or more.
 */
export function showProvinceFilter(trips: readonly StaffTripView[]): boolean {
  return originProvinces(trips).length >= 2;
}

/** The trips departing from `province`; all of them for "". */
export function filterByProvince(
  trips: readonly StaffTripView[],
  province: string,
): StaffTripView[] {
  return province ? trips.filter((t) => t.origin.province === province) : [...trips];
}

/** The chosen province, or "" (all) once no trip departs from it any more. */
export function resolveProvince(chosen: string, trips: readonly StaffTripView[]): string {
  return originProvinces(trips).includes(chosen) ? chosen : "";
}

/**
 * A scheduled trip whose check-in window has opened (`checkInOpensAt` is the server's rule).
 * Device clock, only for the card's emphasis: the server enforces the window on every write.
 */
export function checkInOpen(trip: StaffTripView, now: number = Date.now()): boolean {
  return trip.status === "scheduled" && now >= Date.parse(trip.checkInOpensAt);
}

/**
 * The check-in bar shows only while the window is open (C1: a departed trip keeps its count but
 * loses the bar), and never on a trip with no passengers.
 */
export function showCheckInBar(trip: StaffTripView, now: number = Date.now()): boolean {
  return trip.passengers > 0 && checkInOpen(trip, now);
}
