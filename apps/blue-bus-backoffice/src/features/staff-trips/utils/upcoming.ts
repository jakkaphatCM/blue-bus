import type { StaffTripView } from "../types";

const BANGKOK_DAY = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Bangkok",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

/** Groups trips by their Asia/Bangkok departure day (`YYYY-MM-DD`), keeping the given order. */
export function groupByBangkokDay(
  trips: readonly StaffTripView[],
): { date: string; trips: StaffTripView[] }[] {
  const groups: { date: string; trips: StaffTripView[] }[] = [];
  for (const trip of trips) {
    const date = BANGKOK_DAY.format(new Date(trip.departureAt));
    const last = groups.at(-1);
    if (last?.date === date) last.trips.push(trip);
    else groups.push({ date, trips: [trip] });
  }
  return groups;
}
