import { describe, expect, it } from "vitest";
import type { BookingDetail, BookingLeg } from "../types";
import { shownBookingStatus } from "./shown-status";
import { bookingDetail } from "./test-booking";

// The fixture's trip arrives at 2026-12-12T10:30:00Z.
const ARRIVAL = "2026-12-12T10:30:00Z";

function withLegArrivals(booking: BookingDetail, arrivals: string[]): BookingDetail {
  const [leg] = booking.legs as [BookingLeg];
  return {
    ...booking,
    legs: arrivals.map((arrivalAt) => ({ ...leg, trip: { ...leg.trip, arrivalAt } })),
  };
}

describe("shownBookingStatus", () => {
  it("keeps a confirmed booking confirmed before its arrival", () => {
    expect(shownBookingStatus(bookingDetail({ serverTime: "2026-12-12T10:29:59Z" }))).toBe(
      "confirmed",
    );
  });

  it("reads a confirmed booking as travelled at and after its arrival (server time)", () => {
    expect(shownBookingStatus(bookingDetail({ serverTime: ARRIVAL }))).toBe("travelled");
    expect(shownBookingStatus(bookingDetail({ serverTime: "2026-12-13T00:00:00Z" }))).toBe(
      "travelled",
    );
  });

  it("judges by the latest arrival over the legs", () => {
    const booking = withLegArrivals(bookingDetail({ serverTime: "2026-12-12T12:00:00Z" }), [
      ARRIVAL,
      "2026-12-12T13:00:00Z",
    ]);
    expect(shownBookingStatus(booking)).toBe("confirmed");
    expect(shownBookingStatus({ ...booking, serverTime: "2026-12-12T13:00:00Z" })).toBe(
      "travelled",
    );
  });

  it("leaves every other status as the API sent it, even after the arrival", () => {
    const after = "2026-12-13T00:00:00Z";
    for (const status of ["pending_payment", "cancelled", "expired"] as const) {
      expect(shownBookingStatus(bookingDetail({ status, serverTime: after }))).toBe(status);
    }
  });

  it("keeps confirmed when there is no leg or the arrival does not parse", () => {
    const after = bookingDetail({ serverTime: "2026-12-13T00:00:00Z" });
    expect(shownBookingStatus({ ...after, legs: [] })).toBe("confirmed");
    expect(shownBookingStatus(withLegArrivals(after, ["not a time"]))).toBe("confirmed");
  });
});
