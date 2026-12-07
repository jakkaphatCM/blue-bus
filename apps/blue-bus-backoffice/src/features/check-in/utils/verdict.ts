import type { CheckInOutcome, CheckInVerdict } from "../types";

export type VerdictTone = "ok" | "info" | "warn" | "muted" | "danger";

const TONES: Record<CheckInOutcome, VerdictTone> = {
  valid: "ok",
  checked_in: "ok",
  already_checked_in: "info",
  wrong_trip: "warn",
  too_early: "warn",
  departed: "muted",
  ticket_cancelled: "danger",
  trip_cancelled: "danger",
  not_paid: "danger",
  invalid_code: "danger",
};

export function verdictTone(o: CheckInOutcome): VerdictTone {
  return TONES[o];
}

/** Splits a check-in result: newly checked in, skipped (already in), and refused. */
export function checkInSummary(results: CheckInVerdict[]): {
  done: CheckInVerdict[];
  skipped: CheckInVerdict[];
  refused: CheckInVerdict[];
} {
  return {
    done: results.filter((v) => v.outcome === "checked_in"),
    skipped: results.filter((v) => v.outcome === "already_checked_in"),
    refused: results.filter(
      (v) => v.outcome !== "checked_in" && v.outcome !== "already_checked_in",
    ),
  };
}
