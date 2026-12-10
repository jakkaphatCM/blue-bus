import { describe, expect, it } from "vitest";
import {
  displayBookingStatus,
  flattenBookingPages,
  isNeverPaid,
  isSummaryAwaiting,
  lastArrivalOf,
  parseBookingTab,
  shouldReportExpiry,
  summaryCardModel,
} from "./booking-list";
import { paidBookingFixture, summaryFixture } from "./test-fixtures";

describe("parseBookingTab", () => {
  it("accepts only the exact history value", () => {
    expect(parseBookingTab("history")).toBe("history");
    expect(parseBookingTab(null)).toBe("upcoming");
    expect(parseBookingTab(undefined)).toBe("upcoming");
    expect(parseBookingTab("")).toBe("upcoming");
    expect(parseBookingTab("HISTORY")).toBe("upcoming");
  });
});

describe("displayBookingStatus", () => {
  const server = "2026-12-06T07:30:00Z";
  it("reads a confirmed booking whose last arrival has passed as completed", () => {
    expect(displayBookingStatus("confirmed", "2026-12-04T03:30:00Z", server)).toBe("completed");
    expect(displayBookingStatus("confirmed", server, server)).toBe("completed");
  });
  it("keeps confirmed before the arrival", () => {
    expect(displayBookingStatus("confirmed", "2026-12-06T07:30:01Z", server)).toBe("confirmed");
  });
  it("leaves other statuses alone", () => {
    expect(displayBookingStatus("completed", "2026-12-09T00:00:00Z", server)).toBe("completed");
    expect(displayBookingStatus("expired", "2026-12-01T00:00:00Z", server)).toBe("expired");
  });
});

describe("lastArrivalOf", () => {
  it("is the arrival of the booking's trip", () => {
    expect(lastArrivalOf(paidBookingFixture())).toBe("2026-12-03T03:00:00Z");
  });
});

describe("isNeverPaid", () => {
  it("is true for expired and for cancelled without a payment", () => {
    expect(isNeverPaid(summaryFixture({ status: "expired" }))).toBe(true);
    expect(isNeverPaid(summaryFixture({ status: "cancelled", paymentStatus: "expired" }))).toBe(
      true,
    );
  });
  it("is false for cancelled after a payment and for other statuses", () => {
    expect(isNeverPaid(summaryFixture({ status: "cancelled", paymentStatus: "succeeded" }))).toBe(
      false,
    );
    expect(isNeverPaid(summaryFixture({ status: "cancelled", paymentStatus: "refunded" }))).toBe(
      false,
    );
    expect(isNeverPaid(summaryFixture({ status: "confirmed" }))).toBe(false);
  });
  it("is false for an expired or cancelled booking that was charged and is owed a refund", () => {
    for (const status of ["expired", "cancelled"] as const) {
      for (const paymentStatus of ["succeeded", "refund_required", "refunded"] as const) {
        expect(isNeverPaid(summaryFixture({ status, paymentStatus }))).toBe(false);
      }
    }
  });
  it("is true for an expired booking whose payment never went through", () => {
    for (const paymentStatus of ["pending", "expired", "failed"] as const) {
      expect(isNeverPaid(summaryFixture({ status: "expired", paymentStatus }))).toBe(true);
    }
  });
});

describe("shouldReportExpiry", () => {
  it("reports once per response while the countdown is out", () => {
    expect(shouldReportExpiry(true, null, "r1")).toBe(true);
    expect(shouldReportExpiry(true, "r1", "r1")).toBe(false);
  });
  it("re-arms when a fresh response for the booking arrives", () => {
    expect(shouldReportExpiry(true, "r1", "r2")).toBe(true);
  });
  it("never reports while the countdown is still running", () => {
    expect(shouldReportExpiry(false, null, "r1")).toBe(false);
    expect(shouldReportExpiry(false, "r1", "r2")).toBe(false);
  });
});

describe("isSummaryAwaiting", () => {
  it("waits on a pending attempt or a succeeded one on a still pending booking", () => {
    expect(isSummaryAwaiting(summaryFixture({ latestPaymentStatus: "pending" }))).toBe(true);
    expect(isSummaryAwaiting(summaryFixture({ latestPaymentStatus: "succeeded" }))).toBe(true);
  });
  it("does not wait otherwise", () => {
    expect(isSummaryAwaiting(summaryFixture({ latestPaymentStatus: "failed" }))).toBe(false);
    expect(isSummaryAwaiting(summaryFixture({ latestPaymentStatus: null }))).toBe(false);
    expect(
      isSummaryAwaiting(summaryFixture({ status: "confirmed", latestPaymentStatus: "succeeded" })),
    ).toBe(false);
  });
});

describe("flattenBookingPages", () => {
  const a = summaryFixture({ id: "A" });
  const b = summaryFixture({ id: "B" });
  const b2 = summaryFixture({ id: "B", reference: "LATER" });
  const c = summaryFixture({ id: "C" });

  it("de-duplicates by id keeping the first occurrence", () => {
    const out = flattenBookingPages([
      { items: [a, b], receivedAt: 1 },
      { items: [b2, c], receivedAt: 2 },
    ]);
    expect(out.map((i) => i.summary)).toEqual([a, b, c]);
  });

  it("pairs each item with its own page's receivedAt", () => {
    const out = flattenBookingPages([
      { items: [a, b], receivedAt: 1000 },
      { items: [b2, c], receivedAt: 121_000 },
    ]);
    expect(out.map((i) => [i.summary.id, i.receivedAt])).toEqual([
      ["A", 1000],
      ["B", 1000],
      ["C", 121_000],
    ]);
  });
});

describe("summaryCardModel", () => {
  it("offers payment on a pending booking", () => {
    expect(summaryCardModel(summaryFixture(), "upcoming", false)).toEqual({
      status: "pending_payment",
      muted: false,
      action: "pay",
      payHref: "/orders/o1/pay",
      showTotal: true,
      showCountdown: true,
      requestPending: false,
      refunded: false,
      operator: false,
      operatorRefund: null,
      operatorKey: null,
      noticeTitleKey: null,
      cancelledWithReference: null,
      refundTag: false,
    });
  });
  it("offers the payment status while an attempt is awaited", () => {
    const s = summaryFixture({ latestPaymentStatus: "pending" });
    expect(summaryCardModel(s, "upcoming", false).action).toBe("awaiting");
  });
  it("sends payment to the pay page of the booking's order", () => {
    const s = summaryFixture({ id: "B2", orderId: "o 7" });
    expect(summaryCardModel(s, "upcoming", false).payHref).toBe("/orders/o%207/pay");
    const awaiting = { ...s, latestPaymentStatus: "pending" as const };
    expect(summaryCardModel(awaiting, "upcoming", false).payHref).toBe("/orders/o%207/pay");
  });
  it("stops offering payment once the countdown is out", () => {
    expect(summaryCardModel(summaryFixture(), "upcoming", true)).toEqual({
      status: "expired",
      muted: true,
      action: null,
      payHref: null,
      showTotal: false,
      showCountdown: false,
      requestPending: false,
      refunded: false,
      operator: false,
      operatorRefund: null,
      operatorKey: null,
      noticeTitleKey: null,
      cancelledWithReference: null,
      refundTag: false,
    });
  });
  it("offers tickets on an upcoming confirmed booking", () => {
    const s = summaryFixture({ status: "confirmed", paymentStatus: "succeeded" });
    expect(summaryCardModel(s, "upcoming", false)).toMatchObject({
      status: "confirmed",
      action: "tickets",
      payHref: null,
      showTotal: true,
      showCountdown: false,
      requestPending: false,
      refunded: false,
      operator: false,
      operatorRefund: null,
      operatorKey: null,
      noticeTitleKey: null,
      cancelledWithReference: null,
      refundTag: false,
    });
  });
  it("shows a travelled booking in history as completed with no action", () => {
    const s = summaryFixture({
      status: "confirmed",
      paymentStatus: "succeeded",
      serverTime: "2026-12-06T00:00:00Z",
    });
    expect(summaryCardModel(s, "history", false)).toEqual({
      status: "completed",
      muted: false,
      action: null,
      payHref: null,
      showTotal: true,
      showCountdown: false,
      requestPending: false,
      refunded: false,
      operator: false,
      operatorRefund: null,
      operatorKey: null,
      noticeTitleKey: null,
      cancelledWithReference: null,
      refundTag: false,
    });
  });
  it("mutes expired and never-paid cancelled bookings", () => {
    for (const s of [
      summaryFixture({ status: "expired" }),
      summaryFixture({ status: "cancelled", paymentStatus: "expired" }),
    ]) {
      expect(summaryCardModel(s, "history", false)).toMatchObject({
        muted: true,
        action: null,
        payHref: null,
        showTotal: false,
      });
    }
  });
  it("reads an awaiting pending booking as expired once the countdown is out", () => {
    const s = summaryFixture({ latestPaymentStatus: "pending" });
    expect(summaryCardModel(s, "upcoming", true)).toEqual({
      status: "expired",
      muted: true,
      action: null,
      payHref: null,
      showTotal: false,
      showCountdown: false,
      requestPending: false,
      refunded: false,
      operator: false,
      operatorRefund: null,
      operatorKey: null,
      noticeTitleKey: null,
      cancelledWithReference: null,
      refundTag: false,
    });
  });
  it("shows the total of an expired or cancelled booking owed a refund, with no action", () => {
    for (const status of ["expired", "cancelled"] as const) {
      const s = summaryFixture({ status, paymentStatus: "refund_required" });
      expect(summaryCardModel(s, "history", false)).toEqual({
        status,
        muted: false,
        action: null,
        payHref: null,
        showTotal: true,
        showCountdown: false,
        requestPending: false,
        refunded: false,
        operator: false,
        operatorRefund: null,
        operatorKey: null,
        noticeTitleKey: null,
        cancelledWithReference: null,
        refundTag: false,
      });
    }
  });
  it("keeps muting an expired booking whose payment expired, failed or never started", () => {
    for (const paymentStatus of ["expired", "failed", "pending"] as const) {
      const s = summaryFixture({ status: "expired", paymentStatus, latestPaymentStatus: null });
      expect(summaryCardModel(s, "history", false)).toMatchObject({
        muted: true,
        showTotal: false,
        action: null,
        payHref: null,
      });
    }
  });
  it("does not mute a cancelled booking that was paid", () => {
    const s = summaryFixture({ status: "cancelled", paymentStatus: "succeeded" });
    expect(summaryCardModel(s, "history", false)).toMatchObject({
      muted: false,
      showTotal: true,
      action: null,
      payHref: null,
    });
  });
  it("reads a travelled confirmed booking as completed even on the upcoming tab", () => {
    const s = summaryFixture({
      status: "confirmed",
      paymentStatus: "succeeded",
      serverTime: "2026-12-06T00:00:00Z",
    });
    expect(summaryCardModel(s, "upcoming", false)).toMatchObject({
      status: "completed",
      action: null,
      payHref: null,
    });
  });
});

describe("summaryCardModel cancellation flags", () => {
  it("flags a confirmed booking with a pending request", () => {
    const s = summaryFixture({ status: "confirmed", cancellationRequestPending: true });
    expect(summaryCardModel(s, "upcoming", false).requestPending).toBe(true);
  });
  it("flags a refunded booking and keeps its total", () => {
    const s = summaryFixture({ status: "cancelled", paymentStatus: "refunded" });
    const m = summaryCardModel(s, "history", false);
    expect(m).toMatchObject({ refunded: true, muted: false, showTotal: true });
  });
});

describe("summaryCardModel operator cancel", () => {
  const cancelled = (over: Parameters<typeof summaryFixture>[0]) =>
    summaryCardModel(
      summaryFixture({
        status: "cancelled",
        cancellationReason: "trip_cancelled",
        tripCancelled: true,
        ...over,
      }),
      "history",
      false,
    );
  it("flags it and carries the full refund (a trip cancel refunds the whole total)", () => {
    const m = cancelled({ paymentStatus: "refunded", total: "2000.00" });
    expect(m.operator).toBe(true);
    expect(m.operatorRefund).toBe("฿2,000.00");
  });
  it("has no refund when it was never charged", () => {
    const m = cancelled({ paymentStatus: "expired" });
    expect(m.operator).toBe(true);
    expect(m.operatorRefund).toBeNull();
  });
  it("is not set for other reasons", () => {
    const m = summaryCardModel(
      summaryFixture({ status: "cancelled", cancellationReason: "customer" }),
      "history",
      false,
    );
    expect(m.operator).toBe(false);
    expect(m.operatorRefund).toBeNull();
    expect(m.noticeTitleKey).toBeNull();
  });
  it("reads a booking cancelled with its order as cancelled, not the operator's", () => {
    const m = summaryCardModel(
      summaryFixture({
        status: "cancelled",
        cancellationReason: "trip_cancelled",
        tripCancelled: false,
        paymentStatus: "expired",
      }),
      "history",
      false,
    );
    expect(m.operator).toBe(false);
    expect(m.noticeTitleKey).toBe("withOrderTitle");
    expect(m.operatorKey).toBe("operatorUnpaidBody");
    expect(m.refundTag).toBe(false);
    expect(m.cancelledWithReference).toBeNull();
  });
  it("names the booking whose trip cancel cancelled it with its order", () => {
    const leg = summaryFixture().legs[0];
    if (!leg) throw new Error("fixture has no leg");
    const withOrder = summaryFixture({
      status: "cancelled",
      cancellationReason: "trip_cancelled",
      tripCancelled: false,
      paymentStatus: "expired",
      cancelledWith: { id: "B2", reference: "RJ33ZR", trip: leg.trip },
    });
    expect(summaryCardModel(withOrder, "history", false).cancelledWithReference).toBe("RJ33ZR");
    const operator = { ...withOrder, tripCancelled: true };
    expect(summaryCardModel(operator, "history", false).cancelledWithReference).toBeNull();
  });
});

describe("summaryCardModel operator notice variants", () => {
  const cancelled = (over: Parameters<typeof summaryFixture>[0]) =>
    summaryCardModel(
      summaryFixture({
        status: "cancelled",
        cancellationReason: "trip_cancelled",
        tripCancelled: true,
        ...over,
      }),
      "history",
      false,
    );
  it("states the refund", () => {
    expect(cancelled({ paymentStatus: "refunded" }).operatorKey).toBe("operatorRefundBody");
    expect(cancelled({ paymentStatus: "refunded" }).noticeTitleKey).toBe("operatorTitle");
  });
  it("hedges when the newest attempt has not settled (read as expired on a dead booking)", () => {
    expect(
      cancelled({ paymentStatus: "expired", latestPaymentStatus: "expired" }).operatorKey,
    ).toBe("operatorPendingBody");
    expect(
      cancelled({ paymentStatus: "expired", latestPaymentStatus: "pending" }).operatorKey,
    ).toBe("operatorPendingBody");
  });
  it("says not charged with no attempt", () => {
    expect(cancelled({ paymentStatus: "expired", latestPaymentStatus: null }).operatorKey).toBe(
      "operatorUnpaidBody",
    );
  });
  it("hides the generic refund tag on an operator card", () => {
    expect(cancelled({ paymentStatus: "refunded" }).refundTag).toBe(false);
  });
});
