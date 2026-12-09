import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import type { Hold, HoldLegInput } from "@/types/hold";
import type { Order } from "@/types/order";
import { classifyHoldError, decideContinue, type ContinueInput } from "./hold-decision";

const NONE: ReadonlySet<string> = new Set();

function hold(...legs: [string, string[]][]): Hold {
  return {
    id: "H1",
    expiresAt: "2026-12-02T10:10:00Z",
    serverTime: "2026-12-02T10:00:00Z",
    legs: legs.map(([id, seatNos]) => ({ trip: { id }, seatNos, price: "850.00", subtotal: "0" })),
    total: "0",
  } as Hold;
}

const REFERENCES = ["AAAAAA", "BBBBBB"];

/**
 * A pending order with one booking per [tripId, seats, departureAt]. The
 * bookings are listed in the given order; departures say which comes first.
 */
function order(...bookings: [string, string[], string][]): Order {
  return {
    id: "o1",
    status: "pending_payment",
    payments: [],
    bookings: bookings.map(([id, seatNos, departureAt], i) => ({
      id: `B${String(i + 1)}`,
      reference: REFERENCES[i],
      trip: { id, departureAt },
      seats: seatNos.map((seatNo) => ({ seatNo })),
    })),
  } as unknown as Order;
}

const DAY1 = "2026-12-03T01:00:00Z";
const DAY3 = "2026-12-05T01:00:00Z";

const ONE: HoldLegInput[] = [{ tripId: "A", seatNos: ["6A", "6B"] }];
const ROUND: HoldLegInput[] = [
  { tripId: "A", seatNos: ["2C", "2D"] },
  { tripId: "B", seatNos: ["2A", "2B"] },
];

function input(over: Partial<ContinueInput> = {}): ContinueInput {
  return {
    known: true,
    signedIn: true,
    busy: false,
    picks: ONE,
    liveHold: null,
    ownByLeg: [NONE],
    pendingOrder: null,
    ...over,
  };
}

describe("decideContinue", () => {
  it("waits while the session is unknown or a hold call runs", () => {
    expect(decideContinue(input({ known: false }))).toEqual({ kind: "wait" });
    expect(decideContinue(input({ busy: true }))).toEqual({ kind: "wait" });
  });

  it("signs a one-way visitor in with today's callback", () => {
    expect(decideContinue(input({ signedIn: false }))).toEqual({
      kind: "signIn",
      href: "/login?callbackUrl=%2Ftrips%2FA%2Fseats%3Fseats%3D6A%2C6B",
    });
  });

  it("signs a round-trip visitor in with both legs in the callback", () => {
    const d = decideContinue(input({ signedIn: false, picks: ROUND, ownByLeg: [NONE, NONE] }));
    expect(d.kind).toBe("signIn");
    const href = d.kind === "signIn" ? d.href : "";
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl") ?? "";
    expect(back).toContain("return=B");
    expect(back).toContain("seats=2C,2D");
    expect(back).toContain("returnSeats=2A,2B");
  });

  it("goes to /hold when the live hold has the same trips and seats", () => {
    expect(
      decideContinue(
        input({ liveHold: hold(["A", ["6B", "6A"]]), ownByLeg: [new Set(["6A", "6B"])] }),
      ),
    ).toEqual({ kind: "toHold" });
    expect(
      decideContinue(
        input({
          picks: ROUND,
          liveHold: hold(["A", ["2C", "2D"]], ["B", ["2A", "2B"]]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toEqual({ kind: "toHold" });
  });

  it("holds again when the live hold's seats differ", () => {
    expect(
      decideContinue(input({ liveHold: hold(["A", ["6A"]]), ownByLeg: [new Set(["6A"])] })),
    ).toEqual({ kind: "hold" });
  });

  it("holds both legs when the live one-way hold covers only the outbound (Review Focus 3)", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          liveHold: hold(["A", ["2C", "2D"]]),
          ownByLeg: [new Set(["2C", "2D"]), NONE],
        }),
      ),
    ).toEqual({ kind: "hold" });
  });

  it("holds when the live hold has the same trips in another order", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          liveHold: hold(["B", ["2A", "2B"]], ["A", ["2C", "2D"]]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toEqual({ kind: "hold" });
  });

  it("goes back to a live pending one-way order with exactly these seats", () => {
    expect(
      decideContinue(
        input({
          pendingOrder: order(["A", ["6A", "6B"], DAY1]),
          ownByLeg: [new Set(["6A", "6B"])],
        }),
      ),
    ).toEqual({ kind: "toOrder", orderId: "o1" });
  });

  it("goes back to a pending round-trip order whose bookings' trips and own seats equal the picks", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          pendingOrder: order(["A", ["2C", "2D"], DAY1], ["B", ["2A", "2B"], DAY3]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toEqual({ kind: "toOrder", orderId: "o1" });
  });

  it("matches the order's bookings by departure, not by list position", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          pendingOrder: order(["B", ["2A", "2B"], DAY3], ["A", ["2C", "2D"], DAY1]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toEqual({ kind: "toOrder", orderId: "o1" });
  });

  it("asks with both references before replacing a round-trip order with other seats", () => {
    expect(
      decideContinue(
        input({
          picks: [
            { tripId: "A", seatNos: ["2C", "2D"] },
            { tripId: "B", seatNos: ["3A", "3B"] },
          ],
          pendingOrder: order(["A", ["2C", "2D"], DAY1], ["B", ["2A", "2B"], DAY3]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toEqual({
      kind: "askReplace",
      ask: {
        orderId: "o1",
        references: ["AAAAAA", "BBBBBB"],
        picks: [
          { tripId: "A", seatNos: ["2C", "2D"] },
          { tripId: "B", seatNos: ["3A", "3B"] },
        ],
        waitingPayment: false,
      },
    });
  });

  it("asks before replacing a live pending order with other seats", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          pendingOrder: order(["A", ["2C", "2D"], DAY1]),
          ownByLeg: [new Set(["2C", "2D"]), NONE],
        }),
      ),
    ).toEqual({
      kind: "askReplace",
      ask: { orderId: "o1", references: ["AAAAAA"], picks: ROUND, waitingPayment: false },
    });
    expect(
      decideContinue(
        input({ pendingOrder: order(["A", ["9A"], DAY1]), ownByLeg: [new Set(["9A"])] }),
      ),
    ).toMatchObject({ kind: "askReplace", ask: { picks: ONE } });
  });

  it("asks instead of going back to a round-trip order from a one-way pick on its outbound", () => {
    expect(
      decideContinue(
        input({
          pendingOrder: order(["A", ["6A", "6B"], DAY1], ["B", ["2A", "2B"], DAY3]),
          ownByLeg: [new Set(["6A", "6B"])],
        }),
      ),
    ).toMatchObject({ kind: "askReplace", ask: { orderId: "o1", picks: ONE } });
  });

  it("asks instead of going back to a round-trip order with its legs reversed", () => {
    expect(
      decideContinue(
        input({
          picks: ROUND,
          pendingOrder: order(["B", ["2A", "2B"], DAY1], ["A", ["2C", "2D"], DAY3]),
          ownByLeg: [new Set(["2C", "2D"]), new Set(["2A", "2B"])],
        }),
      ),
    ).toMatchObject({ kind: "askReplace", ask: { picks: ROUND } });
  });

  it("holds when nothing is in the way", () => {
    expect(decideContinue(input())).toEqual({ kind: "hold" });
  });
});

function apiError(code: string, fields: ApiError["fields"] = []): ApiError {
  return { status: 409, code, fields };
}

describe("classifyHoldError", () => {
  it("names the taken seats of the failing leg", () => {
    const e = apiError("SEATS_UNAVAILABLE", [
      { field: "legs[1].seatNos", code: "SEATS_UNAVAILABLE", params: { seatNos: ["2B"] } },
    ]);
    expect(classifyHoldError(e, ROUND)).toEqual({
      kind: "seatsTaken",
      byLeg: [{ legIndex: 1, seatNos: ["2B"] }],
    });
  });

  it("names both legs in order", () => {
    const e = apiError("SEATS_UNAVAILABLE", [
      { field: "legs[1].seatNos", code: "SEATS_UNAVAILABLE", params: { seatNos: ["2B"] } },
      { field: "legs[0].seatNos", code: "SEATS_UNAVAILABLE", params: { seatNos: ["2C"] } },
    ]);
    expect(classifyHoldError(e, ROUND)).toEqual({
      kind: "seatsTaken",
      byLeg: [
        { legIndex: 0, seatNos: ["2C"] },
        { legIndex: 1, seatNos: ["2B"] },
      ],
    });
  });

  it("falls back to every picked seat of the first leg when no seat is named", () => {
    expect(classifyHoldError(apiError("SEATS_UNAVAILABLE"), ONE)).toEqual({
      kind: "seatsTaken",
      byLeg: [{ legIndex: 0, seatNos: ["6A", "6B"] }],
    });
  });

  it("reads the closed leg from the field name, defaulting to the first", () => {
    const e = apiError("TRIP_NOT_BOOKABLE", [
      { field: "legs[1].tripId", code: "TRIP_NOT_BOOKABLE" },
    ]);
    expect(classifyHoldError(e, ROUND)).toEqual({ kind: "notBookable", legIndex: 1 });
    expect(classifyHoldError(apiError("TRIP_NOT_BOOKABLE"), ONE)).toEqual({
      kind: "notBookable",
      legIndex: 0,
    });
  });

  it("asks about a pending order the page did not know", () => {
    const e = apiError("PENDING_BOOKING_EXISTS", [
      {
        field: "replaceOrderId",
        code: "PENDING_BOOKING_EXISTS",
        params: { orderId: "o9", references: ["ZZ1", "ZZ2"] },
      },
    ]);
    expect(classifyHoldError(e, ROUND)).toEqual({
      kind: "pendingBooking",
      ask: { orderId: "o9", references: ["ZZ1", "ZZ2"], picks: ROUND, waitingPayment: false },
    });
  });

  it("points back to an order whose payment is in progress", () => {
    const e = apiError("PAYMENT_IN_PROGRESS", [
      {
        field: "replaceOrderId",
        code: "PAYMENT_IN_PROGRESS",
        params: { orderId: "o9", references: ["ZZ1"] },
      },
    ]);
    expect(classifyHoldError(e, ONE)).toEqual({
      kind: "paymentInProgress",
      ask: { orderId: "o9", references: ["ZZ1"], picks: ONE, waitingPayment: true },
    });
  });

  it("passes any other code through", () => {
    expect(classifyHoldError(apiError("TRIP_NOT_FOUND"), ONE)).toEqual({
      kind: "other",
      code: "TRIP_NOT_FOUND",
      field: null,
    });
    expect(classifyHoldError(apiError("INTERNAL_SERVER_ERROR"), ONE)).toEqual({
      kind: "other",
      code: "INTERNAL_SERVER_ERROR",
      field: null,
    });
  });

  it("carries a leg's field code on a validation error", () => {
    const mismatch = apiError("VALIDATION_FAILED", [
      { field: "legs[1].seatNos", code: "SEAT_COUNT_MISMATCH", params: { expected: 2 } },
    ]);
    expect(classifyHoldError(mismatch, ROUND)).toEqual({
      kind: "other",
      code: "VALIDATION_FAILED",
      field: { code: "SEAT_COUNT_MISMATCH", params: { expected: 2 } },
    });
    const order = apiError("VALIDATION_FAILED", [
      { field: "legs[1].tripId", code: "INVALID_RETURN_TRIP" },
    ]);
    expect(classifyHoldError(order, ROUND)).toMatchObject({
      field: { code: "INVALID_RETURN_TRIP", params: {} },
    });
  });

  it("keeps the generic validation text when no leg field is named", () => {
    const e = apiError("VALIDATION_FAILED", [{ field: "legs", code: "REQUIRED" }]);
    expect(classifyHoldError(e, ONE)).toEqual({
      kind: "other",
      code: "VALIDATION_FAILED",
      field: null,
    });
  });
});
