import { formatTime } from "@/lib/format-date";
import type {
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
/** A moved departure must clear the latest live hold by this much (API `HoldDeadlineMargin`). */
const HOLD_DEADLINE_MARGIN_MS = 5 * 60_000;

const ORDER: Record<TripStep, number> = { scheduled: 0, departed: 1, completed: 2 };

const rank = (s: TripStatus): number => (s === "cancelled" ? -1 : ORDER[s]);

export function sourceChip(v: Pick<TripOpsView, "source">): TripSource {
  return v.source;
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
