import { describe, expect, it } from "vitest";
import type { Booking } from "@/types/booking";
import type { Order } from "@/types/order";
import { payStage, shouldPollBookingForLateResult, shouldPollForLateResult } from "./payment-state";
import { bookingFixture, orderFixture, paymentFixture } from "./test-fixtures";

function order(over: Partial<Order>): Order {
  return orderFixture(over);
}

describe("payStage", () => {
  it("shows the form for a live order without attempts", () => {
    expect(payStage(order({}), 60_000)).toBe("form");
  });

  // Review Focus 1: a reload mid-wait resumes the wait, never a second form.
  it("waits while the latest attempt is pending, even after the deadline", () => {
    const o = order({ payments: [paymentFixture("pending")] });
    expect(payStage(o, 60_000)).toBe("waiting");
    expect(payStage(o, 0)).toBe("waiting");
  });

  it("keeps waiting while a pending order's latest attempt already succeeded", () => {
    const o = order({ payments: [paymentFixture("succeeded")] });
    expect(payStage(o, 60_000)).toBe("waiting");
    expect(payStage(o, 0)).toBe("waiting");
  });

  it("returns to the form after a failed attempt while live", () => {
    expect(payStage(order({ payments: [paymentFixture("failed")] }), 60_000)).toBe("form");
  });

  // Review Focus 2: at zero the form is gone, with or without earlier attempts.
  it("is closed at zero remaining when no attempt is pending", () => {
    expect(payStage(order({}), 0)).toBe("closed");
    expect(payStage(order({}), -500)).toBe("closed");
    expect(payStage(order({ payments: [paymentFixture("failed")] }), 0)).toBe("closed");
  });

  it("is closed for an expired, cancelled or paid order", () => {
    expect(payStage(order({ status: "expired" }), 60_000)).toBe("closed");
    expect(payStage(order({ status: "cancelled" }), 60_000)).toBe("closed");
    expect(
      payStage(order({ status: "paid", payments: [paymentFixture("succeeded")] }), 60_000),
    ).toBe("closed");
  });
});

describe("shouldPollForLateResult", () => {
  const expiresAt = "2026-12-02T18:40:00Z";
  const at = Date.parse(expiresAt);
  const expired = (status: Parameters<typeof paymentFixture>[0]) =>
    order({ status: "expired", expiresAt, payments: [paymentFixture(status)] });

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

  it("is false without attempts or when the order is not expired", () => {
    expect(shouldPollForLateResult(order({ status: "expired", expiresAt }), at + 1000)).toBe(false);
    expect(
      shouldPollForLateResult(
        order({ expiresAt, payments: [paymentFixture("expired")] }),
        at + 1000,
      ),
    ).toBe(false);
  });
});

describe("shouldPollBookingForLateResult", () => {
  const expiresAt = "2026-12-02T18:40:00Z";
  const at = Date.parse(expiresAt);
  const booking = (over: Partial<Booking>): Booking => ({
    ...bookingFixture(),
    expiresAt,
    ...over,
  });

  it("is true for an expired booking whose order's attempt reads expired, inside the window", () => {
    const b = booking({ status: "expired", latestPaymentStatus: "expired" });
    expect(shouldPollBookingForLateResult(b, at + 29_999)).toBe(true);
    expect(shouldPollBookingForLateResult(b, at + 30_000)).toBe(false);
  });

  it("is false once resolved, without an attempt or while pending", () => {
    expect(
      shouldPollBookingForLateResult(
        booking({ status: "expired", latestPaymentStatus: "refund_required" }),
        at,
      ),
    ).toBe(false);
    expect(
      shouldPollBookingForLateResult(booking({ status: "expired", latestPaymentStatus: null }), at),
    ).toBe(false);
    expect(shouldPollBookingForLateResult(booking({ latestPaymentStatus: "expired" }), at)).toBe(
      false,
    );
  });
});
