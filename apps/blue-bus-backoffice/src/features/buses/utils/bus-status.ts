import { blockReasonKey } from "@/lib/catalogue-block";
import type { BusDeleteVerdict, BusLayoutVerdict, BusUpcomingTrip } from "../types";

/** Upcoming trips split by what trip edit would do with the bus; each group keeps the API's order. */
export function splitUpcomingTrips(trips: readonly BusUpcomingTrip[]): {
  booked: BusUpcomingTrip[];
  movable: BusUpcomingTrip[];
} {
  return {
    booked: trips.filter((t) => !t.movable),
    movable: trips.filter((t) => t.movable),
  };
}

/** The message key of why the layout is locked, or null when it may change. */
export function layoutLockKey(verdict: BusLayoutVerdict): string | null {
  return verdict.allowed ? null : blockReasonKey(verdict.reason);
}

/** The message key of why the bus cannot be deleted, or null when it may be. */
export function deleteBlockKey(verdict: BusDeleteVerdict): string | null {
  return verdict.allowed ? null : blockReasonKey(verdict.reason);
}
