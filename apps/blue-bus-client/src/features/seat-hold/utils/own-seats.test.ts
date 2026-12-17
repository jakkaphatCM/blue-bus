import { describe, expect, it } from "vitest";
import type { Hold } from "@/types/hold";
import type { Order } from "@/types/order";
import {
  currentReservation,
  EXPIRED_HOLD_GRACE_MS,
  ownSeatsFor,
  reservationSeats,
  type OwnReservation,
} from "./own-seats";
import { seat, seatMap } from "./test-fixtures";

const EXPIRES = Date.parse("2026-12-02T10:10:00Z");

function hold(tripId = "T1"): Hold {
  const trip = { ...seatMap().trip, id: tripId };
  return {
    id: "H1",
    expiresAt: "2026-12-02T10:10:00Z",
    serverTime: "2026-12-02T10:00:00Z",
    legs: [{ trip, seatNos: ["1A", "1B"], price: "550.00", subtotal: "1100.00" }],
    total: "1100.00",
  };
}

function order(tripId = "T1", seatNos = ["1C", "1D"]): Order {
  const trip = { ...seatMap().trip, id: tripId };
  return {
    id: "o1",
    status: "pending_payment",
    createdAt: "2026-12-02T10:00:00Z",
    expiresAt: "2026-12-02T10:10:00Z",
    serverTime: "2026-12-02T10:02:00Z",
    contact: { phone: "0812345678", email: "a@b.co" },
    total: "1100.00",
    paidAt: null,
    cancelledAt: null,
    cancellationReason: null,
    cancellation: { allowed: true, reason: null },
    bookings: [
      {
        id: "B1",
        reference: "BX7K2M",
        status: "pending_payment",
        trip,
        seats: seatNos.map((seatNo, i) => ({ seatNo, passengerPosition: i + 1, price: "550.00" })),
        passengers: seatNos.map((_, i) => ({
          position: i + 1,
          fullName: `P ${String(i + 1)}`,
          idType: "passport",
          idLast4: "4567",
        })),
        total: "1100.00",
        requestDeadline: "2026-12-03T01:00:00Z",
        refund: null,
        cancellationReason: null,
        tripCancelled: false,
      },
    ],
    payments: [],
    paymentStatus: "pending",
    paymentGateway: "simulator",
  };
}

function holdRes(tripId = "T1", offsetMs = 0): OwnReservation {
  return { kind: "hold", hold: hold(tripId), offsetMs };
}

function orderRes(tripId = "T1", offsetMs = 0): OwnReservation {
  return { kind: "order", order: order(tripId), offsetMs };
}

const heldMap = seatMap([seat("1A", "held"), seat("1B", "held"), seat("1C"), seat("1D")]);
const allHeld = seatMap(["1A", "1B", "1C", "1D"].map((n) => seat(n, "held")));

describe("ownSeatsFor: a hold", () => {
  it("is the leg's seats while the hold is live, whatever the map shows", () => {
    expect(ownSeatsFor(holdRes(), "T1", seatMap(), EXPIRES - 1000)).toEqual(["1A", "1B"]);
  });

  it("judges liveness on the server clock", () => {
    // Device clock 5 minutes fast: its 10:14 is the server's 10:09.
    const deviceNow = EXPIRES + 4 * 60_000;
    expect(ownSeatsFor(holdRes("T1", -5 * 60_000), "T1", heldMap, deviceNow)).toEqual(["1A", "1B"]);
  });

  it("keeps an expired hold's seats within the grace only while the map still shows them held", () => {
    const map = seatMap([seat("1A", "held"), seat("1B", "available"), seat("1C"), seat("1D")]);
    expect(ownSeatsFor(holdRes(), "T1", map, EXPIRES + 5000)).toEqual(["1A"]);
  });

  it("drops an expired hold's seats the map shows as anything but held", () => {
    const map = seatMap([seat("1A", "booked"), seat("1B", "blocked"), seat("1C"), seat("1D")]);
    expect(ownSeatsFor(holdRes(), "T1", map, EXPIRES + 5000)).toEqual([]);
    expect(ownSeatsFor(holdRes(), "T1", undefined, EXPIRES + 5000)).toEqual([]);
  });

  it("drops every seat once the grace is over, even if the map shows them held", () => {
    expect(ownSeatsFor(holdRes(), "T1", heldMap, EXPIRES + EXPIRED_HOLD_GRACE_MS + 1)).toEqual([]);
  });

  it("ignores a leg on another trip and a missing reservation", () => {
    expect(ownSeatsFor(holdRes("T2"), "T1", heldMap, EXPIRES - 1000)).toEqual([]);
    expect(ownSeatsFor(null, "T1", heldMap, EXPIRES - 1000)).toEqual([]);
  });
});

describe("ownSeatsFor: a pending order", () => {
  it("is the order's seats on this trip while it is live", () => {
    expect(ownSeatsFor(orderRes(), "T1", seatMap(), EXPIRES - 1000)).toEqual(["1C", "1D"]);
    expect(ownSeatsFor(orderRes("T2"), "T1", allHeld, EXPIRES - 1000)).toEqual([]);
  });

  it("keeps them just after the deadline only while the map still shows them held", () => {
    const map = seatMap([seat("1A"), seat("1B"), seat("1C", "held"), seat("1D")]);
    expect(ownSeatsFor(orderRes(), "T1", map, EXPIRES + 5000)).toEqual(["1C"]);
  });

  it("drops them once the deadline plus the grace is over", () => {
    expect(ownSeatsFor(orderRes(), "T1", allHeld, EXPIRES + EXPIRED_HOLD_GRACE_MS + 1)).toEqual([]);
  });
});

describe("currentReservation", () => {
  it("is the hold when there is one, even with a pending order cached", () => {
    const r = currentReservation(
      { hold: hold(), receivedAt: Date.parse("2026-12-02T10:00:00Z") },
      { order: order(), receivedAt: Date.parse("2026-12-02T10:02:00Z") },
    );
    expect(r?.kind).toBe("hold");
    expect(ownSeatsFor(r, "T1", allHeld, EXPIRES - 1000)).toEqual(["1A", "1B"]);
  });

  it("is the pending order without a hold", () => {
    const r = currentReservation(
      { hold: null, receivedAt: 0 },
      { order: order(), receivedAt: Date.parse("2026-12-02T10:02:00Z") },
    );
    expect(r?.kind).toBe("order");
    expect(ownSeatsFor(r, "T1", allHeld, EXPIRES - 1000)).toEqual(["1C", "1D"]);
  });

  it("carries the server-clock offset of the snapshot it came from", () => {
    // The order answered 10:02 server time, received at device 10:07.
    const r = currentReservation(undefined, {
      order: order(),
      receivedAt: Date.parse("2026-12-02T10:07:00Z"),
    });
    expect(r?.offsetMs).toBe(-5 * 60_000);
  });

  it("is null with neither", () => {
    expect(currentReservation(undefined, undefined)).toBeNull();
    expect(
      currentReservation({ hold: null, receivedAt: 0 }, { order: null, receivedAt: 0 }),
    ).toBeNull();
  });
});

describe("reservationSeats", () => {
  it("lists the reservation's seats on one trip", () => {
    expect(reservationSeats(holdRes(), "T1")).toEqual(["1A", "1B"]);
    expect(reservationSeats(orderRes(), "T1")).toEqual(["1C", "1D"]);
    expect(reservationSeats(orderRes(), "T2")).toEqual([]);
  });

  it("finds a round-trip order's seats on either trip", () => {
    const out = order("T1", ["1C", "1D"]);
    const back = order("T2", ["2A", "2B"]).bookings;
    const round: OwnReservation = {
      kind: "order",
      order: { ...out, bookings: [...out.bookings, ...back] },
      offsetMs: 0,
    };
    expect(reservationSeats(round, "T1")).toEqual(["1C", "1D"]);
    expect(reservationSeats(round, "T2")).toEqual(["2A", "2B"]);
  });
});
