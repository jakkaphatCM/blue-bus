import { describe, expect, it } from "vitest";
import { lateRefund, paidRoundTrip, pendingRoundTrip, tripCancelled } from "./test-fixtures";
import { orderNotice, orderSeatNos } from "./order-display";

describe("orderNotice", () => {
  it("reads a whole-attempt refund as the trip-cancel refund", () => {
    expect(orderNotice(tripCancelled())).toBe("tripCancelRefund");
  });

  it("reads a late success as a refund owed", () => {
    expect(orderNotice(lateRefund())).toBe("refundRequired");
  });

  it("puts a refund owed before the order's own status", () => {
    expect(orderNotice({ ...pendingRoundTrip(), paymentStatus: "refund_required" })).toBe(
      "refundRequired",
    );
  });

  it("reads a paid order as paid", () => {
    expect(orderNotice(paidRoundTrip())).toBe("paid");
  });

  it("reads an expired order without a late success as expired", () => {
    expect(orderNotice({ ...lateRefund(), paymentStatus: "expired", payments: [] })).toBe(
      "expired",
    );
  });

  it("reads a cancelled order without a refund as cancelled", () => {
    expect(
      orderNotice({
        ...tripCancelled(),
        cancellationReason: "customer",
        paymentStatus: "pending",
        payments: [],
      }),
    ).toBe("cancelled");
  });

  it("has no notice while the order awaits payment", () => {
    expect(orderNotice(pendingRoundTrip())).toBeNull();
  });
});

describe("orderSeatNos", () => {
  it("lists every booking's seats in departure order", () => {
    const o = pendingRoundTrip();
    expect(orderSeatNos({ bookings: [...o.bookings].reverse() })).toEqual(["6A", "6B", "3C", "3D"]);
  });
});
