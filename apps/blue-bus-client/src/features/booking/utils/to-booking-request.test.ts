import { describe, expect, it } from "vitest";
import { holdFixture, valuesFixture } from "./test-fixtures";
import { toBookingRequest } from "./to-booking-request";

describe("toBookingRequest", () => {
  it("maps passenger i to seat i of each leg and normalizes", () => {
    const body = toBookingRequest(holdFixture("T1", ["1A", "1B"]), valuesFixture());
    expect(body).toEqual({
      holdId: "H1",
      contact: { phone: "0812345678", email: "somchai@example.com" },
      passengers: [
        {
          fullName: "Somchai Jaidee",
          idType: "national_id",
          idNumber: "1103701234521",
          seats: [{ tripId: "T1", seatNo: "1A" }],
        },
        {
          fullName: "John O'Neil",
          idType: "passport",
          idNumber: "AA1234567",
          seats: [{ tripId: "T1", seatNo: "1B" }],
        },
      ],
    });
  });
});
