import { addDays, bangkokDateKey } from "@/lib/bangkok-time";

interface HomeHrefTrip {
  departureAt: string;
  origin: { id: string };
  destination: { id: string };
}

/**
 * The home page with the search form prefilled from a trip: where a cancelled
 * hold goes back to. A departure day already past in Bangkok is left out, so
 * the form falls back to today. A round trip adds the return day; a past one
 * becomes the day after the form's departure (as the form prefills it), so
 * the link stays a round trip: without `return` the form opens one-way.
 */
export function homeHref(
  trip: HomeHrefTrip | undefined,
  today: string,
  returnTrip?: { departureAt: string },
): string {
  if (!trip) return "/";
  const params = new URLSearchParams({ from: trip.origin.id, to: trip.destination.id });
  const date = bangkokDateKey(new Date(trip.departureAt));
  if (date >= today) params.set("date", date);
  if (returnTrip) {
    const back = bangkokDateKey(new Date(returnTrip.departureAt));
    params.set("return", back >= today ? back : addDays(params.get("date") ?? today, 1));
  }
  return `/?${params.toString()}`;
}
