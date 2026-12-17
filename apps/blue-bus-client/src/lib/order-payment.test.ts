import { describe, expect, it } from "vitest";
import type { Payment, PaymentStatus } from "@/types/booking";
import type { Order, OrderStatus } from "@/types/order";
import { isAwaitingResult, isBookingAwaiting, latestPayment } from "./order-payment";

function payment(id: string, status: PaymentStatus): Payment {
  return {
    id,
    status,
    amount: "2200.00",
    failureReason: null,
    authorizeUri: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  };
}

function order(status: OrderStatus, ...payments: Payment[]): Order {
  return { id: "o1", status, payments } as unknown as Order;
}

describe("latestPayment", () => {
  it("is undefined without attempts and the first (newest) otherwise", () => {
    expect(latestPayment(order("pending_payment"))).toBeUndefined();
    expect(
      latestPayment(order("pending_payment", payment("P2", "pending"), payment("P1", "failed")))
        ?.id,
    ).toBe("P2");
  });
});

describe("isAwaitingResult", () => {
  it("is true when the latest attempt is pending, false after a failure", () => {
    expect(
      isAwaitingResult(order("pending_payment", payment("P2", "pending"), payment("P1", "failed"))),
    ).toBe(true);
    expect(
      isAwaitingResult(order("pending_payment", payment("P2", "failed"), payment("P1", "pending"))),
    ).toBe(false);
    expect(isAwaitingResult(order("expired", payment("P1", "expired")))).toBe(false);
    expect(isAwaitingResult(order("pending_payment"))).toBe(false);
    expect(isAwaitingResult(undefined)).toBe(false);
  });

  // An order read that still says pending while the attempt already reads
  // succeeded is mid-confirm: keep waiting for the paid order.
  it("is true while a pending order's latest attempt already succeeded", () => {
    expect(isAwaitingResult(order("pending_payment", payment("P1", "succeeded")))).toBe(true);
  });

  it("is false once the order itself is paid", () => {
    expect(isAwaitingResult(order("paid", payment("P1", "succeeded")))).toBe(false);
  });
});

describe("isBookingAwaiting", () => {
  it("is true while the order's latest attempt is pending", () => {
    expect(isBookingAwaiting({ status: "pending_payment", latestPaymentStatus: "pending" })).toBe(
      true,
    );
  });

  it("is true while a pending booking's latest attempt already succeeded", () => {
    expect(isBookingAwaiting({ status: "pending_payment", latestPaymentStatus: "succeeded" })).toBe(
      true,
    );
  });

  it("is false without an attempt, after a failure, or once confirmed", () => {
    expect(isBookingAwaiting({ status: "pending_payment", latestPaymentStatus: null })).toBe(false);
    expect(isBookingAwaiting({ status: "pending_payment", latestPaymentStatus: "failed" })).toBe(
      false,
    );
    expect(isBookingAwaiting({ status: "confirmed", latestPaymentStatus: "succeeded" })).toBe(
      false,
    );
  });

  // A booking refunded on its own keeps latestPaymentStatus "succeeded".
  it("is false for a cancelled booking whose order payment succeeded", () => {
    expect(isBookingAwaiting({ status: "cancelled", latestPaymentStatus: "succeeded" })).toBe(
      false,
    );
  });
});
