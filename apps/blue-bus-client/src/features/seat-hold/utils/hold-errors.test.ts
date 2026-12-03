import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { unavailableSeatsFrom } from "./hold-errors";

describe("unavailableSeatsFrom", () => {
  it("collects unavailable seat numbers across legs", () => {
    const error: ApiError = {
      status: 409,
      code: "SEATS_UNAVAILABLE",
      fields: [
        {
          field: "legs[0].seatNos",
          code: "SEAT_UNAVAILABLE",
          params: { tripId: "T1", seatNos: ["6A", "6B"] },
        },
        {
          field: "legs[1].seatNos",
          code: "SEAT_UNAVAILABLE",
          params: { tripId: "T2", seatNos: ["6B", 7, "3C"] },
        },
        { field: "legs[1].seatNos", code: "SEAT_UNAVAILABLE" },
      ],
    };
    expect(unavailableSeatsFrom(error)).toEqual(["6A", "6B", "3C"]);
  });

  it("returns nothing for other error codes", () => {
    const error: ApiError = {
      status: 422,
      code: "VALIDATION_FAILED",
      fields: [{ field: "legs[0].seatNos", code: "SEAT_NOT_FOUND", params: { seatNos: ["99Z"] } }],
    };
    expect(unavailableSeatsFrom(error)).toEqual([]);
  });
});
