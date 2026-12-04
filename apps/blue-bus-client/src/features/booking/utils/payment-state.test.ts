import { describe, expect, it } from "vitest";
import type { Booking, Payment, PaymentStatus } from "@/types/booking";
import { payStage, shouldPollForLateResult } from "./payment-state";
import { bookingFixture } from "./test-fixtures";

function payment(status: PaymentStatus): Payment {
  return {
    id: "P1",
    status,
    amount: "1100.00",
    failureReason: status === "failed" ? "card_declined" : null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  };
}

function booking(over: Partial<Booking>): Booking {
  return { ...bookingFixture(), ...over };
}

describe("payStage", () => {
  it("shows the form for a live booking without attempts", () => {
    expect(payStage(booking({}), 60_000)).toBe("form");
  });

  // Review Focus 1: a reload mid-wait resumes the wait, never a second form.
  it("waits while the latest attempt is pending, even after the deadline", () => {
    const b = booking({ payments: [payment("pending")] });
    expect(payStage(b, 60_000)).toBe("waiting");
    expect(payStage(b, 0)).toBe("waiting");
  });

  it("keeps waiting while a pending booking's latest attempt already succeeded", () => {
    const b = booking({ payments: [payment("succeeded")] });
    expect(payStage(b, 60_000)).toBe("waiting");
    expect(payStage(b, 0)).toBe("waiting");
  });

  it("returns to the form after a failed attempt while live", () => {
    expect(payStage(booking({ payments: [payment("failed")] }), 60_000)).toBe("form");
  });

  // Review Focus 2: at zero the form is gone, with or without earlier attempts.
  it("is closed at zero remaining when no attempt is pending", () => {
    expect(payStage(booking({}), 0)).toBe("closed");
    expect(payStage(booking({}), -500)).toBe("closed");
    expect(payStage(booking({ payments: [payment("failed")] }), 0)).toBe("closed");
  });

  it("is closed for an expired or confirmed booking", () => {
    expect(payStage(booking({ status: "expired" }), 60_000)).toBe("closed");
    expect(
      payStage(booking({ status: "confirmed", payments: [payment("succeeded")] }), 60_000),
    ).toBe("closed");
  });
});

describe("shouldPollForLateResult", () => {
  const expiresAt = "2026-12-02T18:40:00Z";
  const at = Date.parse(expiresAt);
  const expired = (status: PaymentStatus) =>
    booking({ status: "expired", expiresAt, payments: [payment(status)] });

  it("is true inside the 30 s window after expiry", () => {
    expect(shouldPollForLateResult(expired("expired"), at + 29_999)).toBe(true);
    expect(shouldPollForLateResult(expired("expired"), at - 1000)).toBe(true);
  });

  it("is false once the window has passed", () => {
    expect(shouldPollForLateResult(expired("expired"), at + 30_000)).toBe(false);
  });

  it("is false when the latest attempt is already resolved", () => {
    expect(shouldPollForLateResult(expired("failed"), at + 1000)).toBe(false);
    expect(shouldPollForLateResult(expired("refund_required"), at + 1000)).toBe(false);
  });

  it("is false without attempts or when the booking is not expired", () => {
    expect(shouldPollForLateResult(booking({ status: "expired", expiresAt }), at + 1000)).toBe(
      false,
    );
    expect(
      shouldPollForLateResult(booking({ expiresAt, payments: [payment("expired")] }), at + 1000),
    ).toBe(false);
  });
});
