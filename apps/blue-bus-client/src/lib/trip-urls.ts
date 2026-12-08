import { bangkokDateKey } from "./bangkok-time";

/** The seat map of a trip. */
export function seatsHref(tripId: string): string {
  return `/trips/${encodeURIComponent(tripId)}/seats`;
}

/**
 * The seat page for one leg (`[a]`) or a round trip (`[a, b]`: `?return=b`).
 * `seats` / `returnSeats` preselect seats, comma-joined, only when non-empty.
 */
export function seatsHrefForLegs(
  tripIds: readonly string[],
  seats: { seats?: string[]; returnSeats?: string[] } = {},
): string {
  const [first = "", second] = tripIds;
  const params = new URLSearchParams();
  if (second) params.set("return", second);
  if (seats.seats?.length) params.set("seats", seats.seats.join(","));
  if (seats.returnSeats?.length) params.set("returnSeats", seats.returnSeats.join(","));
  const query = params.toString();
  return `${seatsHref(first)}${query ? `?${query}` : ""}`;
}

export interface TripRef {
  id: string;
  departureAt: string;
  origin: { id: string };
  destination: { id: string };
}

/**
 * The results page for a trip: one-way when `ret` is absent, otherwise the
 * round search (`return` = the return's Bangkok date) with `out` chosen.
 */
export function resultsHref(out: TripRef, ret?: TripRef): string {
  const params = new URLSearchParams({
    from: out.origin.id,
    to: out.destination.id,
    date: bangkokDateKey(new Date(out.departureAt)),
  });
  if (ret) {
    params.set("return", bangkokDateKey(new Date(ret.departureAt)));
    params.set("out", out.id);
  }
  return `/trips?${params.toString()}`;
}
