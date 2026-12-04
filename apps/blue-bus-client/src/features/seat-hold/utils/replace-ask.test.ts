import { describe, expect, it } from "vitest";
import type { Booking, Payment, PaymentStatus } from "@/types/booking";
import { paymentInProgressAsk, replaceAskFor } from "./replace-ask";

function payment(status: PaymentStatus): Payment {
  return {
    id: "P1",
    status,
    amount: "1100.00",
    failureReason: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  };
}

function booking(...payments: Payment[]): Booking {
  return { id: "B1", reference: "BX7K2M", status: "pending_payment", payments } as Booking;
}

describe("replaceAskFor", () => {
  it("asks for consent when the booking has no attempt", () => {
    expect(replaceAskFor(booking(), ["2A"])).toEqual({
      bookingId: "B1",
      reference: "BX7K2M",
      seatNos: ["2A"],
      waitingPayment: false,
    });
  });

  it("waits when the latest attempt awaits its result", () => {
    expect(replaceAskFor(booking(payment("pending")), ["2A"]).waitingPayment).toBe(true);
  });

  it("asks for consent when the latest attempt failed", () => {
    expect(
      replaceAskFor(booking(payment("failed"), payment("pending")), ["2A"]).waitingPayment,
    ).toBe(false);
  });
});

describe("paymentInProgressAsk", () => {
  it("turns the 409's booking into a waiting ask", () => {
    expect(paymentInProgressAsk({ bookingId: "B9", reference: "ZZ1" }, ["3C", "3D"])).toEqual({
      bookingId: "B9",
      reference: "ZZ1",
      seatNos: ["3C", "3D"],
      waitingPayment: true,
    });
  });
});
