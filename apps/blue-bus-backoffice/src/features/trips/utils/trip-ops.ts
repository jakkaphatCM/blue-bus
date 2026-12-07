import type { ApiError } from "@/lib/api-error";
import { formatTime } from "@/lib/format-date";
import type {
  AdminTrip,
  CancelPreview,
  DeleteBlock,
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

/** A moment the trip UI changes: `refetch` when the server's rules change there too. */
export interface TripBoundary {
  /** Epoch ms. */
  at: number;
  refetch: boolean;
}

/**
 * The next moment after `now` at which a scheduled trip's UI changes: the
 * booking cutoff (−15m), the depart window (−5m) and departure (overdue
 * starts), each judged by the server, so refetched; then the overdue
 * duration's next minute (under an hour) or hour, a re-render only. The
 * nearest across `trips`; null when none is scheduled.
 */
export function nextTripBoundary(
  trips: readonly Pick<TripOpsView, "status" | "departureAt">[],
  now: number,
): TripBoundary | null {
  let best: TripBoundary | null = null;
  for (const trip of trips) {
    if (trip.status !== "scheduled") continue;
    const dep = Date.parse(trip.departureAt);
    const fixed = [dep - BOOKING_CUTOFF_MS, dep - DEPART_WINDOW_MS, dep].find((b) => b > now);
    let next: TripBoundary;
    if (fixed !== undefined) {
      next = { at: fixed, refetch: true };
    } else {
      const step = now - dep < 3_600_000 ? 60_000 : 3_600_000;
      next = { at: dep + (Math.floor((now - dep) / step) + 1) * step, refetch: false };
    }
    if (best === null || next.at < best.at || (next.at === best.at && next.refetch)) best = next;
  }
  return best;
}

/** A step that moves a trip forward: it is never back to scheduled. */
export type ForwardStep = Exclude<TripStep, "scheduled">;
/** A step that moves a trip back one status: it is never on to completed. */
export type BackStep = Exclude<TripStep, "completed">;

const isForward = (s: TripStep): s is ForwardStep => s !== "scheduled";
const isBack = (s: TripStep): s is BackStep => s !== "completed";

/** The first allowed step that moves the trip forward, or null. */
export function primaryStep(v: Pick<TripOpsView, "status" | "allowedSteps">): ForwardStep | null {
  return (
    v.allowedSteps.find((s): s is ForwardStep => isForward(s) && rank(s) > rank(v.status)) ?? null
  );
}

/** The allowed step that moves the trip back one status, or null. */
export function undoStep(v: Pick<TripOpsView, "status" | "allowedSteps">): BackStep | null {
  return v.allowedSteps.find((s): s is BackStep => isBack(s) && rank(s) < rank(v.status)) ?? null;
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

export type CancelLineKey =
  "paid" | "pending" | "liveHolds" | "pendingRequests" | "roundTrips" | "emails";

const CANCEL_LINES: readonly CancelLineKey[] = [
  "paid",
  "pending",
  "liveHolds",
  "pendingRequests",
  "roundTrips",
  "emails",
];

/** The preview's lines the cancel dialog lists: only counts above zero, in the mockup's order. */
export function cancelLines(p: CancelPreview): { key: CancelLineKey; count: number }[] {
  return CANCEL_LINES.filter((key) => p[key] > 0).map((key) => ({ key, count: p[key] }));
}

const DELETE_REASONS: readonly DeleteBlock[] = ["generated", "has_bookings", "held"];

/** `TRIP_NOT_DELETABLE`'s `params.reason`, or null when the error carries none we know. */
export function deleteBlockedReason(error: ApiError): DeleteBlock | null {
  if (error.code !== "TRIP_NOT_DELETABLE") return null;
  const reason = error.fields.find((f) => f.field === "TRIP_NOT_DELETABLE")?.params?.reason;
  return DELETE_REASONS.find((r) => r === reason) ?? null;
}
