import { describe, expect, it } from "vitest";
import {
  bookingNotice,
  bookingSeatNos,
  ticketGroups,
  joinFilled,
  passengerSeats,
  seatsHref,
  shownBookingStatus,
} from "./booking-display";
import type { Payment, Ticket } from "@/types/booking";
import { bookingFixture } from "./test-fixtures";

describe("shownBookingStatus", () => {
  it("reads a pending booking as expired once its countdown hits zero", () => {
    expect(shownBookingStatus("pending_payment", "expired")).toBe("expired");
  });

  it("keeps the API status otherwise", () => {
    expect(shownBookingStatus("pending_payment", "lastMinute")).toBe("pending_payment");
    expect(shownBookingStatus("pending_payment", null)).toBe("pending_payment");
    expect(shownBookingStatus("expired", "active")).toBe("expired");
    expect(shownBookingStatus("cancelled", "expired")).toBe("cancelled");
  });
});

describe("passengerSeats", () => {
  it("lists passengers by position with their seats", () => {
    expect(passengerSeats(bookingFixture()).map((p) => [p.passenger.fullName, p.seatNos])).toEqual([
      ["สมชาย ใจดี", ["6A"]],
      ["Jane Doe", ["6B"]],
    ]);
  });
});

describe("bookingSeatNos", () => {
  it("lists every seat of every leg", () => {
    expect(bookingSeatNos(bookingFixture())).toEqual(["6A", "6B"]);
  });
});

describe("seatsHref", () => {
  it("links to the trip's seat map", () => {
    expect(seatsHref("01 X")).toBe("/trips/01%20X/seats");
  });
});

describe("joinFilled", () => {
  it("joins the filled-in parts with a dot", () => {
    expect(joinFilled(["สมชาย ใจดี", "บัตรประชาชน •••• 4521"])).toBe(
      "สมชาย ใจดี · บัตรประชาชน •••• 4521",
    );
  });

  it("leaves out empty parts and their dot", () => {
    expect(joinFilled(["", "บัตรประชาชน •••• 4521"])).toBe("บัตรประชาชน •••• 4521");
    expect(joinFilled(["สมชาย ใจดี", ""])).toBe("สมชาย ใจดี");
  });

  it("is empty when nothing is filled in", () => {
    expect(joinFilled(["", ""])).toBe("");
  });
});

describe("bookingNotice", () => {
  const attempt = (status: Payment["status"]): Payment => ({
    id: "P1",
    status,
    amount: "1100.00",
    failureReason: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  });

  it("is confirmed for a confirmed booking", () => {
    expect(bookingNotice({ ...bookingFixture(), status: "confirmed" })).toBe("confirmed");
  });

  // The API's paymentStatus summary is the one definition of "refund owed".
  it("is refund for an expired booking whose paymentStatus is refund_required", () => {
    const b = { ...bookingFixture(), status: "expired" as const };
    expect(
      bookingNotice({
        ...b,
        paymentStatus: "refund_required",
        payments: [attempt("refund_required")],
      }),
    ).toBe("refund");
  });

  it("is expired for an expired booking whose paymentStatus is not refund_required", () => {
    const b = { ...bookingFixture(), status: "expired" as const };
    expect(bookingNotice({ ...b, paymentStatus: "expired" })).toBe("expired");
    expect(bookingNotice({ ...b, paymentStatus: "expired", payments: [attempt("expired")] })).toBe(
      "expired",
    );
    // The summary wins over the attempts list.
    expect(
      bookingNotice({ ...b, paymentStatus: "expired", payments: [attempt("refund_required")] }),
    ).toBe("expired");
  });

  it("is null while pending or for other statuses", () => {
    expect(bookingNotice(bookingFixture())).toBeNull();
    expect(bookingNotice({ ...bookingFixture(), status: "cancelled" })).toBeNull();
  });
});

describe("ticketGroups", () => {
  const ticket = (id: string, legIndex: number, position: number, seatNo: string): Ticket => ({
    id,
    status: "valid",
    qrToken: `BBT1.${id}.SIG`,
    passengerPosition: position,
    legIndex,
    seatNo,
    checkedInAt: null,
  });

  it("groups by leg and names passengers by position", () => {
    const b = {
      ...bookingFixture(),
      tickets: [ticket("K3", 1, 1, "7A"), ticket("K1", 0, 1, "6A"), ticket("K2", 0, 2, "6B")],
    };
    const groups = ticketGroups(b);
    expect(groups.map((g) => g.legIndex)).toEqual([0, 1]);
    expect(groups[0]?.tickets.map((x) => [x.seatNo, x.name])).toEqual([
      ["6A", "สมชาย ใจดี"],
      ["6B", "Jane Doe"],
    ]);
    expect(groups[1]?.tickets.map((x) => [x.seatNo, x.name])).toEqual([["7A", "สมชาย ใจดี"]]);
  });

  it("is empty without tickets", () => {
    expect(ticketGroups(bookingFixture())).toEqual([]);
  });
});
