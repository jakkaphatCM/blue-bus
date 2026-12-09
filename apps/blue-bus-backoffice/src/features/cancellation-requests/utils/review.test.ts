import { describe, expect, it } from "vitest";
import type { BookingLeg, CancellationRequest, ReviewBooking, Ticket } from "../types";
import {
  canApprove,
  firstDeparture,
  isDecidable,
  legSeats,
  paymentLine,
  previousRows,
  seatsLabel,
  ticketSummary,
} from "./review";

const leg = (departureAt: string, seats: string[]): BookingLeg =>
  ({
    trip: { departureAt },
    seats: seats.map((seatNo, i) => ({ seatNo, passengerPosition: i + 1, price: "550.00" })),
    subtotal: "1100.00",
  }) as BookingLeg;

const ticket = (status: Ticket["status"]): Ticket => ({
  id: "t",
  status,
  passengerPosition: 1,
  legIndex: 0,
  seatNo: "1A",
  qrToken: null,
});

describe("firstDeparture", () => {
  it("is the earliest leg departure, whatever the leg order", () => {
    expect(
      firstDeparture([leg("2026-12-15T14:00:00Z", ["8A"]), leg("2026-12-12T13:00:00Z", ["6A"])]),
    ).toBe("2026-12-12T13:00:00Z");
  });
});

describe("legSeats / seatsLabel", () => {
  const outbound = leg("2026-12-12T13:00:00Z", ["6A", "6B"]);
  const legs = [outbound, leg("2026-12-15T14:00:00Z", ["8A", "8B"])];

  it("lists one leg's seats", () => {
    expect(legSeats(outbound)).toBe("6A, 6B");
  });

  it("joins the legs with the given word", () => {
    expect(seatsLabel(legs, "และ")).toBe("6A, 6B และ 8A, 8B");
    expect(seatsLabel([outbound], "และ")).toBe("6A, 6B");
  });
});

describe("ticketSummary", () => {
  it("all valid", () => {
    expect(ticketSummary([ticket("valid"), ticket("valid")])).toEqual({
      count: 2,
      state: "all_valid",
    });
  });

  it("a used ticket means someone checked in", () => {
    expect(ticketSummary([ticket("valid"), ticket("used"), ticket("used")])).toEqual({
      count: 3,
      state: "checked_in",
      used: 2,
    });
  });

  it("all cancelled after an approval", () => {
    expect(ticketSummary([ticket("cancelled"), ticket("cancelled")])).toEqual({
      count: 2,
      state: "all_cancelled",
    });
  });

  it("anything else counts the valid ones", () => {
    expect(ticketSummary([ticket("valid"), ticket("expired")])).toEqual({
      count: 2,
      state: "partly_valid",
      valid: 1,
    });
  });

  it("no tickets", () => {
    expect(ticketSummary([])).toEqual({ count: 0, state: "none" });
  });
});

describe("paymentLine", () => {
  const booking = (over: Partial<ReviewBooking>) => ({
    total: "1300.00",
    paymentStatus: "succeeded" as const,
    refund: null,
    confirmedAt: "2026-12-05T07:58:00Z",
    ...over,
  });

  it("shows the booking's own refund", () => {
    expect(
      paymentLine(
        booking({
          paymentStatus: "refunded",
          refund: { amount: "1300.00", refundedAt: "2026-12-06T02:00:00Z" },
        }),
      ),
    ).toEqual({ amount: "1300.00", status: "refunded", at: "2026-12-06T02:00:00Z" });
  });

  it("shows a paid booking's total at its confirmation", () => {
    expect(paymentLine(booking({}))).toEqual({
      amount: "1300.00",
      status: "succeeded",
      at: "2026-12-05T07:58:00Z",
    });
  });

  it("shows an unpaid booking's total with its payment status and no time", () => {
    expect(paymentLine(booking({ paymentStatus: "failed", confirmedAt: null }))).toEqual({
      amount: "1300.00",
      status: "failed",
      at: null,
    });
  });
});

describe("previousRows", () => {
  it("always shows approved, rejected and withdrawn; pending and lapsed only when present", () => {
    expect(previousRows({ pending: 0, approved: 2, rejected: 0, withdrawn: 1, lapsed: 0 })).toEqual(
      [
        { status: "approved", count: 2 },
        { status: "rejected", count: 0 },
        { status: "withdrawn", count: 1 },
      ],
    );
    expect(previousRows({ pending: 1, approved: 0, rejected: 0, withdrawn: 0, lapsed: 3 })).toEqual(
      [
        { status: "pending", count: 1 },
        { status: "approved", count: 0 },
        { status: "rejected", count: 0 },
        { status: "withdrawn", count: 0 },
        { status: "lapsed", count: 3 },
      ],
    );
  });
});

describe("isDecidable", () => {
  const request = (status: CancellationRequest["status"]): CancellationRequest => ({
    id: "r",
    status,
    reason: "other",
    note: null,
    createdAt: "2026-12-06T07:35:00Z",
    decidedAt: null,
    decisionNote: null,
  });

  it("only a pending request can be decided (lapsed is shown, not pending)", () => {
    expect(isDecidable(request("pending"))).toBe(true);
    for (const status of ["approved", "rejected", "withdrawn", "lapsed"] as const) {
      expect(isDecidable(request(status)), status).toBe(false);
    }
  });
});

describe("canApprove", () => {
  it("is blocked once a ticket is used", () => {
    expect(canApprove([ticket("valid"), ticket("used")])).toBe(false);
  });
  it("is allowed otherwise", () => {
    expect(canApprove([])).toBe(true);
    expect(canApprove([ticket("valid"), ticket("valid")])).toBe(true);
    expect(canApprove([ticket("cancelled")])).toBe(true);
  });
});
