import { formatClock, type TimeLocale } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import type { Hold } from "@/types/hold";

export interface ResumeMessage {
  /** The `hold.*` key of the banner text. */
  key: "resume" | "resumeRound";
  /** The `hold.*` key of its route part. */
  routeKey: "route" | "routeRound";
  from: string;
  to: string;
  /** The first leg's departure time; null for a round trip, which omits it. */
  departure: string | null;
}

/** What the resume banner says about a live hold: one trip, or a round trip without a departure. */
export function resumeMessage(hold: Hold, locale: TimeLocale): ResumeMessage | null {
  const first = hold.legs[0];
  if (!first) return null;
  const from = stationLabel(first.trip.origin, locale);
  const to = stationLabel(first.trip.destination, locale);
  if (hold.legs.length > 1) {
    return { key: "resumeRound", routeKey: "routeRound", from, to, departure: null };
  }
  return {
    key: "resume",
    routeKey: "route",
    from,
    to,
    departure: formatClock(first.trip.departureAt, locale),
  };
}
