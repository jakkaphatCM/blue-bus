import type { StaffTripView } from "../types";

/** The origin provinces of the trips, each once, in Thai order. */
export function originProvinces(trips: readonly StaffTripView[]): string[] {
  return [...new Set(trips.map((t) => t.origin.province))].sort((a, b) => a.localeCompare(b, "th"));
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

/** The check-in bar shows once the window is open or someone has checked in (never on cancelled). */
export function showCheckInBar(trip: StaffTripView, now: number = Date.now()): boolean {
  if (trip.status === "cancelled" || trip.passengers <= 0) return false;
  return checkInOpen(trip, now) || trip.checkedIn > 0;
}
