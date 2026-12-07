import { formatTime } from "@/lib/format-date";
import type {
  AdminTrip,
  CancelPreview,
  EditLocks,
  LockedField,
  LockReason,
  TripOpsView,
  TripSource,
  TripStatus,
  TripStep,
} from "../types";

/** Depart opens this long before the departure time (API `DepartWindow`). */
const DEPART_WINDOW_MS = 5 * 60_000;
/** Online booking closes this long before departure (API `BookingCutoff`). */
const BOOKING_CUTOFF_MS = 15 * 60_000;
/** A moved departure must clear the latest live hold by this much (API `HoldDeadlineMargin`). */
const HOLD_DEADLINE_MARGIN_MS = 5 * 60_000;

const ORDER: Record<TripStep, number> = { scheduled: 0, departed: 1, completed: 2 };

const rank = (s: TripStatus): number => (s === "cancelled" ? -1 : ORDER[s]);

export function sourceChip(v: Pick<TripOpsView, "source">): TripSource {
  return v.source;
}

/** A list item's source as the detail's `source` reads it (API `tripSource`): override wins, then the slot. */
export function tripSource(t: Pick<AdminTrip, "scheduleId" | "scheduleOverride">): TripSource {
  if (t.scheduleOverride) return "override";
  return t.scheduleId !== null ? "schedule" : "manual";
}

/** Whole minutes an overdue trip is past its departure at `now`, at least 1. */
export function overdueMinutes(departureAt: string, now: number): number {
  return Math.max(1, Math.floor((now - Date.parse(departureAt)) / 60_000));
}

/** Whether online booking has closed at `now` (15 minutes before departure). */
export function bookingCutoffPassed(departureAt: string, now: number): boolean {
  return now >= Date.parse(departureAt) - BOOKING_CUTOFF_MS;
}

/** The first allowed step that moves the trip forward, or null. */
export function primaryStep(v: Pick<TripOpsView, "status" | "allowedSteps">): TripStatus | null {
  return v.allowedSteps.find((s) => rank(s) > rank(v.status)) ?? null;
}

/** The allowed step that moves the trip back one status, or null. */
export function undoStep(v: Pick<TripOpsView, "status" | "allowedSteps">): TripStatus | null {
  return v.allowedSteps.find((s) => rank(s) < rank(v.status)) ?? null;
}

/** "HH:MM" (Asia/Bangkok) from which Depart is allowed. */
export function departAvailableAt(v: Pick<TripOpsView, "departureAt">): string {
  return formatTime(new Date(Date.parse(v.departureAt) - DEPART_WINDOW_MS).toISOString());
}

/** "HH:MM" (Asia/Bangkok) a moved departure must be at or after, given the latest live hold expiry. */
export function holdDeadlineTime(deadline: string): string {
  return formatTime(new Date(Date.parse(deadline) + HOLD_DEADLINE_MARGIN_MS).toISOString());
}

/**
 * Why an edit field is locked: "live" when a confirmed booking, live pending booking or
 * hold locks everything, "history" when only old booking rows lock the bus, else null.
 */
export function lockedReason(field: LockedField, v: { locks: EditLocks }): LockReason | null {
  if (!v.locks[field]) return null;
  return v.locks.route ? "live" : "history";
}

export interface CancelSummary extends CancelPreview {
  /** Whether cancelling touches any booking, hold or request. */
  affected: boolean;
}

export function cancelSummary(p: CancelPreview): CancelSummary {
  return {
    ...p,
    affected: p.paid + p.pending + p.liveHolds + p.pendingRequests > 0,
  };
}
