import type { RouteDetail, RouteScheduleUsage } from "../types";
import { weekdaysLabel, type Translate } from "./weekdays";

/** The `{count}` of a refusal sentence, read from the route's verdicts. */
export function blockCount(route: RouteDetail, reason: string | null): number {
  switch (reason) {
    case "has_active_schedules":
      return route.deactivate.activeSchedules.length;
    case "has_upcoming_trips":
      return route.deactivate.upcomingTrips.length;
    case "has_trips":
      return route.delete.tripCount;
    case "has_schedules":
      return route.delete.scheduleCount;
    default:
      return 0;
  }
}

/** "08:00 · ทุกวัน · 11-1101": a slot that blocks the deactivation. */
export function scheduleLine(slot: RouteScheduleUsage, t: Translate): string {
  return `${slot.departureTime} · ${weekdaysLabel(slot.weekdays, t)} · ${slot.busPlate}`;
}
