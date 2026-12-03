import { bangkokDateKey } from "@/lib/bangkok-time";

interface HomeHrefTrip {
  departureAt: string;
  origin: { id: string };
  destination: { id: string };
}

/**
 * The home page with the search form prefilled from a trip: where a cancelled
 * hold goes back to. A departure day already past in Bangkok is left out, so
 * the form falls back to today.
 */
export function homeHref(trip: HomeHrefTrip | undefined, today: string): string {
  if (!trip) return "/";
  const params = new URLSearchParams({ from: trip.origin.id, to: trip.destination.id });
  const date = bangkokDateKey(new Date(trip.departureAt));
  if (date >= today) params.set("date", date);
  return `/?${params.toString()}`;
}
