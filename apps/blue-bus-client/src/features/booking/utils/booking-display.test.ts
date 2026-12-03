import { describe, expect, it } from "vitest";
import type { Booking } from "@/types/booking";
import { bookingSeatNos, passengerSeats, seatsHref, shownBookingStatus } from "./booking-display";
import { holdFixture } from "./test-fixtures";

function bookingFixture(): Booking {
  const leg = holdFixture("T1").legs[0];
  if (!leg) throw new Error("fixture has no leg");
  return {
    id: "B1",
    reference: "BX7K2M",
    status: "pending_payment",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    contact: { phone: "0812345678", email: "a@example.com" },
    passengers: [
      { position: 2, fullName: "Jane Doe", idType: "passport", idLast4: "4567" },
      { position: 1, fullName: "สมชาย ใจดี", idType: "national_id", idLast4: "4521" },
    ],
    legs: [
      {
        trip: leg.trip,
        seats: [
          { seatNo: "6A", passengerPosition: 1, price: "550.00" },
          { seatNo: "6B", passengerPosition: 2, price: "550.00" },
        ],
        subtotal: "1100.00",
      },
    ],
    total: "1100.00",
  };
}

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
