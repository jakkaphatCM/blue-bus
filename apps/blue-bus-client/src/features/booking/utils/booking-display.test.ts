import { describe, expect, it } from "vitest";
import {
  bookingSeatNos,
  joinFilled,
  passengerSeats,
  seatsHref,
  shownBookingStatus,
} from "./booking-display";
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
