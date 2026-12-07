import { describe, expect, it } from "vitest";
import type { CheckInOutcome } from "../types";
import { checkInSummary, verdictTone, type VerdictTone } from "./verdict";
import { verdict } from "./test-check-in";

describe("verdictTone", () => {
  it.each<[CheckInOutcome, VerdictTone]>([
    ["valid", "ok"],
    ["checked_in", "ok"],
    ["already_checked_in", "info"],
    ["wrong_trip", "warn"],
    ["too_early", "warn"],
    ["departed", "muted"],
    ["ticket_cancelled", "danger"],
    ["trip_cancelled", "danger"],
    ["not_paid", "danger"],
    ["invalid_code", "danger"],
  ])("maps %s to %s", (outcome, tone) => {
    expect(verdictTone(outcome)).toBe(tone);
  });
});

describe("checkInSummary", () => {
  it("splits a mixed result into done, skipped and refused", () => {
    const a = verdict({ outcome: "checked_in", ticketId: "a" });
    const b = verdict({ outcome: "already_checked_in", ticketId: "b" });
    const c = verdict({ outcome: "ticket_cancelled", ticketId: "c" });
    const d = verdict({ outcome: "checked_in", ticketId: "d" });
    expect(checkInSummary([a, b, c, d])).toEqual({ done: [a, d], skipped: [b], refused: [c] });
  });

  it("is empty for no results", () => {
    expect(checkInSummary([])).toEqual({ done: [], skipped: [], refused: [] });
  });
});
