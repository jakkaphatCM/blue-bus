import { describe, expect, it } from "vitest";
import type { Booking, Payment, PaymentStatus } from "@/types/booking";
import { isAwaitingResult, latestPayment } from "./booking-payment";

function payment(id: string, status: PaymentStatus): Payment {
  return {
    id,
    status,
    amount: "1100.00",
    failureReason: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  };
}

function withPayments(...payments: Payment[]): Booking {
  return { id: "B1", status: "pending_payment", payments } as Booking;
}

function confirmedWith(...payments: Payment[]): Booking {
  return { id: "B1", status: "confirmed", payments } as Booking;
}

describe("latestPayment", () => {
  it("is undefined without attempts and the first (newest) otherwise", () => {
    expect(latestPayment(withPayments())).toBeUndefined();
    expect(latestPayment(withPayments(payment("P2", "pending"), payment("P1", "failed")))?.id).toBe(
      "P2",
    );
  });
});

describe("isAwaitingResult", () => {
  it("is true when the latest attempt is pending, false after a failure", () => {
    expect(isAwaitingResult(withPayments(payment("P2", "pending"), payment("P1", "failed")))).toBe(
      true,
    );
    expect(isAwaitingResult(withPayments(payment("P2", "failed"), payment("P1", "pending")))).toBe(
      false,
    );
    expect(isAwaitingResult(withPayments(payment("P1", "expired")))).toBe(false);
    expect(isAwaitingResult(withPayments())).toBe(false);
    expect(isAwaitingResult(undefined)).toBe(false);
  });

  // A booking read that still says pending while the attempt already reads
  // succeeded is mid-confirm: keep waiting for the confirmed booking.
  it("is true while a pending booking's latest attempt already succeeded", () => {
    expect(isAwaitingResult(withPayments(payment("P1", "succeeded")))).toBe(true);
  });

  it("is false once the booking itself is confirmed", () => {
    expect(isAwaitingResult(confirmedWith(payment("P1", "succeeded")))).toBe(false);
  });
});
