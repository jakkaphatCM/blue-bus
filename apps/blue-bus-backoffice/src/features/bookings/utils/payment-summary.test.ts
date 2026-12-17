import { describe, expect, it } from "vitest";
import type { BookingAttempt } from "../types";
import { attemptsSummary } from "./payment-summary";

const attempt = (over: Partial<BookingAttempt>): BookingAttempt => ({
  id: "p",
  status: "succeeded",
  amount: "1300.00",
  failureReason: null,
  createdAt: "2026-12-11T02:14:50Z",
  resolvedAt: "2026-12-11T02:15:00Z",
  late: false,
  gateway: "simulator",
  gatewayChargeId: null,
  gatewayFailureCode: null,
  ...over,
});

describe("attemptsSummary", () => {
  it("is null without attempts", () => {
    expect(attemptsSummary([])).toBeNull();
  });

  it("counts the attempts and takes the newest (first) one's status and result time", () => {
    expect(
      attemptsSummary([
        attempt({ id: "p2" }),
        attempt({ id: "p1", status: "failed", resolvedAt: "2026-12-11T02:14:00Z" }),
      ]),
    ).toEqual({ count: 2, status: "succeeded", at: "2026-12-11T02:15:00Z" });
  });

  it("uses the send time while the newest attempt has no result", () => {
    expect(attemptsSummary([attempt({ status: "pending", resolvedAt: null })])).toEqual({
      count: 1,
      status: "pending",
      at: "2026-12-11T02:14:50Z",
    });
  });
});
