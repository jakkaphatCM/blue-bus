import { createTranslator } from "next-intl";
import { describe, expect, it } from "vitest";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import type { ApiError } from "@/lib/api-error";
import type { Booking, Cancellation, CancellationRequest } from "@/types/booking";
import {
  cancelledNotice,
  cancellationCard,
  cancellationErrorAction,
  cancellationRequestSchema,
  deadlineDelayMs,
  firstDepartureOf,
  formatDeadline,
  formatDeparture,
  formatStamp,
  MAX_TIMER_MS,
  operatorAttemptUndecided,
  operatorNoticeKey,
  operatorRefund,
  refundAmount,
  reselectTarget,
  withOrderActions,
  serverNowMs,
  showsPayWarning,
} from "./cancellation";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import {
  bookingFixture,
  paidRoundTrip,
  pendingRoundTrip,
  paidBookingFixture,
} from "./test-fixtures";

const DEADLINE = "2026-12-02T01:00:00Z";
const DEADLINE_MS = Date.parse(DEADLINE);

function request(status: CancellationRequest["status"]): CancellationRequest {
  return {
    id: "R1",
    status,
    reason: "change_of_plans",
    note: null,
    createdAt: "2026-12-01T10:00:00Z",
    decidedAt: null,
    decisionNote: null,
  };
}

function paid(c: Partial<Cancellation>, over: Partial<Booking> = {}): Booking {
  const base = bookingFixture();
  return {
    ...base,
    status: "confirmed",
    paymentStatus: "succeeded",
    confirmedAt: "2026-12-01T09:00:00Z",
    cancellation: {
      kind: "request",
      allowed: true,
      reason: null,
      deadline: DEADLINE,
      requestDeadline: DEADLINE,
      request: null,
      ...c,
    },
    ...over,
  };
}

describe("serverNowMs", () => {
  it("is the device now shifted by the server offset", () => {
    const b = bookingFixture(); // serverTime 18:30:00Z
    const received = Date.parse("2026-12-02T18:30:05Z"); // device clock 5s ahead
    expect(serverNowMs(b, received, received + 3000)).toBe(Date.parse("2026-12-02T18:30:03Z"));
  });
});

describe("cancellationCard", () => {
  it("offers a request until the deadline and blocks from it", () => {
    const b = paid({});
    expect(cancellationCard(b, DEADLINE_MS - 1)).toEqual({ view: "request", deadline: DEADLINE });
    expect(cancellationCard(b, DEADLINE_MS)).toEqual({ view: "blocked", reason: "past_cutoff" });
  });

  it("tells a booking made inside the last day apart", () => {
    const b = paid(
      { allowed: false, reason: "past_cutoff", deadline: null },
      {
        confirmedAt: DEADLINE,
      },
    );
    expect(cancellationCard(b, DEADLINE_MS + 1000)).toEqual({
      view: "blocked",
      reason: "past_cutoff_at_booking",
    });
    const early = paid({ allowed: false, reason: "past_cutoff", deadline: null });
    expect(cancellationCard(early, DEADLINE_MS + 1000)).toEqual({
      view: "blocked",
      reason: "past_cutoff",
    });
  });

  it("needs a confirmation to withdraw only from the deadline", () => {
    const b = paid({ allowed: false, reason: "request_pending", request: request("pending") });
    expect(cancellationCard(b, DEADLINE_MS - 1)).toEqual({
      view: "pending",
      request: request("pending"),
      withdrawNeedsConfirm: false,
    });
    expect(cancellationCard(b, DEADLINE_MS)).toMatchObject({ withdrawNeedsConfirm: true });
  });

  it("shows a rejected request, by status or by reason", () => {
    const r = request("rejected");
    expect(cancellationCard(paid({ allowed: false, request: r }), 0)).toEqual({
      view: "rejected",
      request: r,
    });
    expect(
      cancellationCard(paid({ allowed: false, reason: "request_rejected", request: r }), 0).view,
    ).toBe("rejected");
  });

  it("shows a lapsed request as blocked", () => {
    const b = paid({ allowed: false, reason: "departed", request: request("lapsed") });
    expect(cancellationCard(b, 0)).toEqual({ view: "blocked", reason: "lapsed" });
  });

  it("treats a withdrawn request as none", () => {
    const b = paid({ request: request("withdrawn") });
    expect(cancellationCard(b, DEADLINE_MS - 1).view).toBe("request");
  });

  it.each(["checked_in", "departed"] as const)("blocks on %s", (reason) => {
    expect(cancellationCard(paid({ allowed: false, reason }), 0)).toEqual({
      view: "blocked",
      reason,
    });
  });

  it("lets checked_in win over a pending request", () => {
    const b = paid({ allowed: false, reason: "checked_in", request: request("pending") });
    expect(cancellationCard(b, 0)).toEqual({ view: "blocked", reason: "checked_in" });
  });

  it("hides on an unpaid booking: it is cancelled with its order, on the pay page", () => {
    expect(cancellationCard(bookingFixture(), 0)).toEqual({ view: "hidden" });
  });

  it("hides when nothing applies", () => {
    expect(cancellationCard(paid({ kind: null, allowed: false }), 0)).toEqual({ view: "hidden" });
    expect(cancellationCard({ ...paid({}), status: "cancelled" }, 0)).toEqual({ view: "hidden" });
    expect(cancellationCard({ ...paid({}), status: "expired" }, 0)).toEqual({ view: "hidden" });
  });
});

describe("cancelledNotice", () => {
  it.each([
    ["request_approved", "approved"],
    ["customer", "customer"],
    ["replaced", "replaced"],
    ["admin", "admin"],
  ] as const)("maps %s", (reason, notice) => {
    expect(cancelledNotice({ ...bookingFixture(), cancellationReason: reason })).toBe(notice);
  });
  it("reads a trip cancel as the operator's only when the booking's own trip was cancelled", () => {
    const b = { ...bookingFixture(), cancellationReason: "trip_cancelled" as const };
    expect(cancelledNotice({ ...b, tripCancelled: true })).toBe("operator");
    // Cancelled with its pending order because the other booking's trip was cancelled.
    expect(cancelledNotice({ ...b, tripCancelled: false })).toBe("withOrder");
  });
  it("is null without a reason", () => {
    expect(cancelledNotice(bookingFixture())).toBeNull();
  });
});

describe("showsPayWarning", () => {
  // Outbound requestDeadline DEADLINE, the return's a day later.
  const later = "2026-12-03T01:00:00Z";
  const base = pendingRoundTrip();
  const order = {
    ...base,
    bookings: base.bookings.map((b, i) => (i === 1 ? { ...b, requestDeadline: later } : b)),
  };
  it("starts at the earliest booking's deadline", () => {
    expect(showsPayWarning(order, DEADLINE_MS - 1)).toBe(false);
    expect(showsPayWarning(order, DEADLINE_MS)).toBe(true);
  });
  it("starts at the return's deadline when only the return books inside it", () => {
    const o = {
      ...order,
      bookings: order.bookings.map((b, i) =>
        i === 0 ? { ...b, requestDeadline: "2026-12-04T01:00:00Z" } : b,
      ),
    };
    expect(showsPayWarning(o, Date.parse(later) - 1)).toBe(false);
    expect(showsPayWarning(o, Date.parse(later))).toBe(true);
  });
  it("is only for a pending order", () => {
    expect(showsPayWarning(paidRoundTrip(), DEADLINE_MS + 1)).toBe(false);
  });
});

describe("cancellationRequestSchema", () => {
  const msgs = (v: unknown) =>
    cancellationRequestSchema.safeParse(v).error?.issues.map((i) => i.message) ?? [];

  it("needs a reason", () => {
    expect(msgs({ note: "" })).toContain("cancellation.form.reasonRequired");
  });
  it("needs a note for other", () => {
    expect(msgs({ reason: "other", note: "  " })).toEqual(["cancellation.form.noteRequired"]);
    expect(msgs({ reason: "change_of_plans", note: "" })).toEqual([]);
  });
  it("caps the trimmed note at 500", () => {
    expect(msgs({ reason: "other", note: "ก".repeat(500) })).toEqual([]);
    expect(msgs({ reason: "other", note: "ก".repeat(501) })).toEqual([
      "cancellation.form.noteTooLong",
    ]);
  });
  it("counts code points, not UTF-16 units", () => {
    expect(msgs({ reason: "other", note: "😀".repeat(500) })).toEqual([]);
    expect(msgs({ reason: "other", note: "😀".repeat(501) })).toEqual([
      "cancellation.form.noteTooLong",
    ]);
  });
  it("trims the note", () => {
    const r = cancellationRequestSchema.parse({ reason: "wrong_booking", note: "  hi " });
    expect(r.note).toBe("hi");
  });
});

describe("cancellationErrorAction", () => {
  const err = (code: string, fields: ApiError["fields"] = []): ApiError => ({
    status: 409,
    code,
    fields,
  });

  it("refetches silently when a request exists", () => {
    expect(cancellationErrorAction(err("CANCELLATION_REQUEST_EXISTS"))).toEqual({
      refetch: true,
      messageKey: null,
    });
  });
  it("names the blocked reason", () => {
    const e = err("CANCELLATION_NOT_ALLOWED", [
      { field: "booking", code: "CANCELLATION_BLOCKED", params: { reason: "departed" } },
    ]);
    expect(cancellationErrorAction(e)).toEqual({
      refetch: true,
      messageKey: "cancellation.blocked.departed",
    });
  });
  it("falls back to the generic message without a reason", () => {
    expect(cancellationErrorAction(err("CANCELLATION_NOT_ALLOWED"))).toEqual({
      refetch: true,
      messageKey: "errors.CANCELLATION_NOT_ALLOWED",
    });
  });
  it.each([
    "CANCELLATION_REQUEST_NOT_PENDING",
    "PAYMENT_IN_PROGRESS",
    "CANCELLATION_REQUIRES_REQUEST",
    "CANCELLATION_REQUEST_NOT_FOUND",
  ])("refetches on %s", (code) => {
    expect(cancellationErrorAction(err(code))).toEqual({
      refetch: true,
      messageKey: `errors.${code}`,
    });
  });
  it("leaves other errors to the message only", () => {
    expect(cancellationErrorAction(err("BOOKING_NOT_FOUND"))).toEqual({
      refetch: false,
      messageKey: "errors.BOOKING_NOT_FOUND",
    });
  });
});

describe("error-path message keys", () => {
  const reasons = [
    "payment_in_progress",
    "checked_in",
    "departed",
    "request_rejected",
    "request_pending",
    "past_cutoff",
    "not_cancellable",
  ];
  const keys = [
    ...reasons.map((r) => `cancellation.blocked.${r}`),
    ...[
      "CANCELLATION_NOT_ALLOWED",
      "CANCELLATION_REQUEST_NOT_PENDING",
      "PAYMENT_IN_PROGRESS",
      "CANCELLATION_REQUIRES_REQUEST",
      "CANCELLATION_REQUEST_NOT_FOUND",
    ].map((c) => `errors.${c}`),
  ];

  it("are exactly what cancellationErrorAction returns", () => {
    const got = reasons.map(
      (r) =>
        cancellationErrorAction({
          status: 409,
          code: "CANCELLATION_NOT_ALLOWED",
          fields: [{ field: "booking", code: "CANCELLATION_BLOCKED", params: { reason: r } }],
        }).messageKey,
    );
    expect(got).toEqual(keys.slice(0, reasons.length));
  });

  it.each([
    ["th", th],
    ["en", en],
  ])("format without arguments in %s", (locale, messages) => {
    const errors: string[] = [];
    const t = createTranslator({
      locale,
      messages,
      onError: (e) => errors.push(e.message),
    });
    for (const key of keys) {
      expect(t(key as never), key).not.toBe(key);
    }
    expect(errors).toEqual([]);
  });
});

describe("cancellation time formats", () => {
  // 2026-12-11 20:00 in Bangkok (a Friday).
  const iso = "2026-12-11T13:00:00Z";

  it("writes a deadline with weekday, year and time", () => {
    expect(formatDeadline(iso, "th")).toBe("ศ. 11 ธ.ค. 2569 20:00 น.");
    expect(formatDeadline(iso, "en")).toBe("Fri, 11 Dec 2026 20:00");
  });
  it("writes a stamp with date, year and time", () => {
    expect(formatStamp(iso, "th")).toBe("11 ธ.ค. 2569 20:00 น.");
    expect(formatStamp(iso, "en")).toBe("11 Dec 2026 20:00");
  });
  it("writes a departure with weekday and time, no year", () => {
    expect(formatDeparture(iso, "th")).toBe("ศ. 11 ธ.ค. 20:00 น.");
    expect(formatDeparture(iso, "en")).toBe("Fri, 11 Dec 20:00");
  });
});

describe("firstDepartureOf", () => {
  it("is the departure of the booking's trip", () => {
    expect(firstDepartureOf(paidBookingFixture())).toBe("2026-12-03T01:00:00Z");
  });
});

describe("deadlineDelayMs", () => {
  it("is the time left until the deadline on the server clock", () => {
    expect(deadlineDelayMs(DEADLINE, DEADLINE_MS - 1500)).toBe(1500);
  });
  it("is null once the deadline is reached or passed", () => {
    expect(deadlineDelayMs(DEADLINE, DEADLINE_MS)).toBeNull();
    expect(deadlineDelayMs(DEADLINE, DEADLINE_MS + 1)).toBeNull();
  });
  it("is capped at the longest delay setTimeout accepts", () => {
    expect(deadlineDelayMs(DEADLINE, DEADLINE_MS - 40 * 86_400_000)).toBe(MAX_TIMER_MS);
  });
});

describe("refundAmount", () => {
  it("is the booking's own refund, unformatted", () => {
    const b = {
      total: "1300.00",
      paymentStatus: "succeeded" as const,
      refund: { amount: "650.00", refundedAt: "2026-12-02T02:00:00Z" },
    };
    expect(refundAmount(b)).toBe("650.00");
  });
  it("is the total when the whole attempt was refunded without a refund row", () => {
    expect(refundAmount({ total: "1300.00", paymentStatus: "refunded", refund: null })).toBe(
      "1300.00",
    );
  });
  it("is null when nothing came back", () => {
    expect(refundAmount({ total: "1300.00", paymentStatus: "succeeded", refund: null })).toBeNull();
  });
});

describe("operatorRefund", () => {
  const operator = (over: Partial<Booking>): Booking => ({
    ...bookingFixture(),
    status: "cancelled",
    cancellationReason: "trip_cancelled",
    ...over,
  });

  it("is the booking's own refund, formatted with formatCurrency", () => {
    const b = operator({
      total: "1300.00",
      paymentStatus: "refunded",
      latestPaymentStatus: "succeeded",
      refund: { amount: "1300.00", refundedAt: "2026-12-02T02:00:00Z" },
    });
    expect(operatorRefund(b)).toBe("฿1,300.00");
  });
  it("is the booking total when the whole attempt was refunded without a refund row", () => {
    const b = operator({ total: "1300.00", paymentStatus: "refunded", refund: null });
    expect(operatorRefund(b)).toBe("฿1,300.00");
  });
  it("is null for a booking that was never charged", () => {
    expect(operatorRefund(operator({ paymentStatus: "expired" }))).toBeNull();
    expect(operatorRefund(operator({}))).toBeNull();
  });
  it("has th and en copy, with the amount for a paid one", () => {
    for (const [locale, messages] of [
      ["th", th],
      ["en", en],
    ] as const) {
      const t = createTranslator({ locale, messages, namespace: "cancellation.cancelled" });
      expect(t("operatorTitle")).not.toBe("operatorTitle");
      expect(t("operatorUnpaidBody")).not.toBe("operatorUnpaidBody");
      expect(t.rich("operatorRefundBody", { amount: "฿2,000.00", b: (c) => c })).toContain(
        "฿2,000.00",
      );
    }
    expect(th.booking.status.cancelledOperator).toBe("ยกเลิกโดยผู้ให้บริการ");
    expect(en.booking.status.cancelledOperator).toBe("Cancelled by the operator");
  });
});

describe("operatorNoticeKey", () => {
  it("names the refund line when money came back", () => {
    expect(operatorNoticeKey("฿2,000.00", false)).toBe("operatorRefundBody");
    expect(operatorNoticeKey("฿2,000.00", true)).toBe("operatorRefundBody");
  });
  it("hedges while a payment attempt has not settled", () => {
    expect(operatorNoticeKey(null, true)).toBe("operatorPendingBody");
  });
  it("says nothing was charged otherwise", () => {
    expect(operatorNoticeKey(null, false)).toBe("operatorUnpaidBody");
  });
  it("has th and en copy for the pending variant", () => {
    expect(th.cancellation.cancelled.operatorPendingBody).toContain("คืน");
    expect(en.cancellation.cancelled.operatorPendingBody).toContain("refunded");
    expect(th.cancellation.cancelled.operatorRefundBody).toContain("คืนเงินแล้ว");
    expect(en.cancellation.cancelled.operatorRefundBody).toContain("Refunded");
  });
});

describe("operatorAttemptUndecided", () => {
  it("is true while the newest attempt is unsettled (the API reads it expired on a dead booking)", () => {
    expect(operatorAttemptUndecided("expired")).toBe(true);
    expect(operatorAttemptUndecided("pending")).toBe(true);
  });
  it("is false with no attempt or a settled one", () => {
    expect(operatorAttemptUndecided(null)).toBe(false);
    for (const status of ["failed", "succeeded", "refund_required", "refunded"] as const) {
      expect(operatorAttemptUndecided(status)).toBe(false);
    }
  });
});

describe("withOrderActions", () => {
  const station = (id: string) => ({
    id,
    nameTh: id,
    nameEn: null,
    province: id,
    provinceEn: null,
    address: `${id} road`,
  });
  const cancelledTrip = (id: string, departureAt: string, from: string, to: string) => ({
    id,
    departureAt,
    arrivalAt: departureAt,
    origin: station(from),
    destination: station(to),
  });
  const withOrder = (cancelledWith: Booking["cancelledWith"]): Booking => ({
    ...bookingFixture(),
    status: "cancelled",
    cancellationReason: "trip_cancelled",
    tripCancelled: false,
    cancelledWith,
  });
  // The fixture's own trip T1 runs S1 -> S2 on 2026-12-03 (Bangkok); NOW is before it.
  const NOW = Date.parse("2026-12-02T18:30:00Z");
  const laterReturn = withOrder({
    id: "B2",
    reference: "RJ33ZR",
    trip: cancelledTrip("T2", "2026-12-04T01:00:00Z", "S2", "S1"),
  });

  it("searches the round trip again, earlier trip first, and rebooks its own trip", () => {
    expect(withOrderActions(laterReturn, "2026-12-02", NOW)).toEqual({
      searchHref: "/?from=S1&to=S2&date=2026-12-03&return=2026-12-04",
      rebookHref: "/trips/T1/seats",
    });
  });
  it("puts the cancelled trip first when it departs earlier", () => {
    const b = withOrder({
      id: "B0",
      reference: "Q7W3PZ",
      trip: cancelledTrip("T0", "2026-12-02T01:00:00Z", "S2", "S1"),
    });
    expect(withOrderActions(b, "2026-12-02", NOW)?.searchHref).toBe(
      "/?from=S2&to=S1&date=2026-12-02&return=2026-12-03",
    );
  });
  it("drops a past day from the search", () => {
    expect(withOrderActions(laterReturn, "2026-12-04", NOW)?.searchHref).toBe(
      "/?from=S1&to=S2&return=2026-12-04",
    );
  });
  it("drops the rebook once its own trip has departed (the search stays)", () => {
    const departed = Date.parse("2026-12-03T01:00:00Z");
    const a = withOrderActions(laterReturn, "2026-12-03", departed);
    expect(a?.rebookHref).toBeNull();
    expect(a?.searchHref).toBe("/?from=S1&to=S2&date=2026-12-03&return=2026-12-04");
    expect(withOrderActions(laterReturn, "2026-12-03", departed - 1)?.rebookHref).toBe(
      "/trips/T1/seats",
    );
  });
  it("is null unless the booking was cancelled with its order and names the other one", () => {
    expect(withOrderActions({ ...laterReturn, tripCancelled: true }, "2026-12-02", NOW)).toBeNull();
    expect(
      withOrderActions({ ...laterReturn, cancellationReason: "customer" }, "2026-12-02", NOW),
    ).toBeNull();
    expect(withOrderActions(withOrder(null), "2026-12-02", NOW)).toBeNull();
  });
});

describe("reselectTarget", () => {
  const trip = bookingFixture().legs[0]?.trip;
  if (!trip) throw new Error("fixture has no leg");
  const base = { ...bookingFixture(), status: "cancelled" as const };
  const today = "2026-12-02";
  const operator = { ...base, cancellationReason: "trip_cancelled" as const, tripCancelled: true };
  it("sends an operator-cancelled booking to a search with the route and day prefilled", () => {
    const b = { ...operator, confirmedAt: null };
    expect(reselectTarget(b, today)).toEqual({
      labelKey: "searchOther",
      href: "/?from=S1&to=S2&date=2026-12-03",
    });
  });
  it("never links to the cancelled trip, even for a paid one", () => {
    const b = { ...operator, confirmedAt: "2026-12-01T10:00:00Z" };
    expect(reselectTarget(b, today)?.href).not.toContain("/trips/");
  });
  it("drops a past day so the form falls back to today", () => {
    expect(reselectTarget(operator, "2026-12-09")?.href).toBe("/?from=S1&to=S2");
  });
  it("keeps the seat picker for an unpaid customer cancel", () => {
    const b = { ...base, cancellationReason: "customer" as const, confirmedAt: null };
    expect(reselectTarget(b, today)).toEqual({
      labelKey: "pickNewSeats",
      href: `/trips/${trip.id}/seats`,
    });
  });
  it("offers only its own trip's seats, even when the order had another booking", () => {
    const b = { ...base, cancellationReason: "replaced" as const, confirmedAt: null };
    expect(reselectTarget(b, today)?.href).toBe(seatsHrefForLegs([trip.id]));
  });
  it("searches one way after an operator cancel (the booking has one trip)", () => {
    expect(reselectTarget(operator, today)?.href).not.toContain("return=");
  });
  it("offers its own still-running trip's seats when it was cancelled with its order", () => {
    const b = { ...base, cancellationReason: "trip_cancelled" as const, confirmedAt: null };
    expect(reselectTarget(b, today)).toEqual({
      labelKey: "pickNewSeats",
      href: seatsHrefForLegs([trip.id]),
    });
  });
  it("offers nothing for a paid non-operator cancel", () => {
    const b = {
      ...base,
      cancellationReason: "request_approved" as const,
      confirmedAt: "2026-12-01T10:00:00Z",
    };
    expect(reselectTarget(b, today)).toBeNull();
  });
});
