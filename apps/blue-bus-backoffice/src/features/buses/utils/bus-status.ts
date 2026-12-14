import type { BusDeleteVerdict, BusDetail, BusUpcomingTrip } from "../types";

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

const BUS_REASONS: ReadonlySet<string> = new Set(["has_trips", "has_schedules"]);

/**
 * The message key of a refusal reason (bus wording); an unknown or missing one
 * gets the generic sentence. A known reason with a count of 0 (a stale bus after
 * a failed refetch) gets its sentence without a count.
 */
export function busBlockReasonKey(reason: string | null, count: number): string {
  if (reason === null || !BUS_REASONS.has(reason)) return "buses.blockReason.unknown";
  return `buses.blockReason.${reason}${count > 0 ? "" : "_any"}`;
}

/** The message key of why the bus cannot be deleted, or null when it may be. */
export function deleteBlockKey(verdict: BusDeleteVerdict): string | null {
  return verdict.allowed
    ? null
    : busBlockReasonKey(verdict.reason, busBlockCount({ delete: verdict }, verdict.reason));
}

/** The `{count}` of a refusal sentence, read from the bus's verdicts. */
export function busBlockCount(bus: Pick<BusDetail, "delete">, reason: string | null): number {
  switch (reason) {
    case "has_trips":
      return bus.delete.tripCount;
    case "has_schedules":
      return bus.delete.scheduleCount;
    default:
      return 0;
  }
}
