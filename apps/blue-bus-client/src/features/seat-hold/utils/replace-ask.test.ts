import { describe, expect, it } from "vitest";
import type { Payment, PaymentStatus } from "@/types/booking";
import type { Order } from "@/types/order";
import { orderReferences, paymentInProgressAsk, replaceAskFor } from "./replace-ask";

const PICKS = [{ tripId: "T1", seatNos: ["2A"] }];
const ROUND = [
  { tripId: "T1", seatNos: ["3C", "3D"] },
  { tripId: "T2", seatNos: ["3A", "3B"] },
];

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

function order(...payments: Payment[]): Order {
  return {
    id: "o1",
    status: "pending_payment",
    payments,
    bookings: [
      { reference: "RETURN", trip: { departureAt: "2026-12-05T01:00:00Z" }, seats: [] },
      { reference: "OUTBND", trip: { departureAt: "2026-12-03T01:00:00Z" }, seats: [] },
    ],
  } as unknown as Order;
}

describe("orderReferences", () => {
  it("lists the bookings' references in departure order", () => {
    expect(orderReferences(order())).toEqual(["OUTBND", "RETURN"]);
  });
});

describe("replaceAskFor", () => {
  it("asks for consent when the order has no attempt", () => {
    expect(replaceAskFor(order(), PICKS)).toEqual({
      orderId: "o1",
      references: ["OUTBND", "RETURN"],
      picks: PICKS,
      waitingPayment: false,
    });
  });

  it("waits when the latest attempt awaits its result", () => {
    expect(replaceAskFor(order(payment("pending")), PICKS).waitingPayment).toBe(true);
  });

  it("asks for consent when the latest attempt failed", () => {
    expect(replaceAskFor(order(payment("failed"), payment("pending")), PICKS).waitingPayment).toBe(
      false,
    );
  });
});

describe("paymentInProgressAsk", () => {
  it("turns the 409's order into a waiting ask", () => {
    expect(paymentInProgressAsk({ orderId: "o9", references: ["ZZ1", "ZZ2"] }, ROUND)).toEqual({
      orderId: "o9",
      references: ["ZZ1", "ZZ2"],
      picks: ROUND,
      waitingPayment: true,
    });
  });
});
