import { describe, expect, it } from "vitest";
import { parseSeatList, seatsHref, signInForSeatsHref } from "./seat-params";

describe("parseSeatList", () => {
  it("reads a comma list of seat numbers, dropping junk and repeats", () => {
    expect(parseSeatList("6A, 6b,,6A,<x>,15D")).toEqual(["6A", "6B", "15D"]);
    expect(parseSeatList(undefined)).toEqual([]);
  });
});

describe("seatsHref", () => {
  it("links to the trip's seat map without a passenger count", () => {
    expect(seatsHref("T1")).toBe("/trips/T1/seats");
  });
});

describe("signInForSeatsHref", () => {
  it("sends a signed-out visitor to sign in and back to the same seats", () => {
    const href = signInForSeatsHref([{ tripId: "T1", seatNos: ["6A", "6B"] }]);
    expect(href).toBe("/login?callbackUrl=%2Ftrips%2FT1%2Fseats%3Fseats%3D6A%2C6B");
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl");
    expect(back).toBe("/trips/T1/seats?seats=6A,6B");
  });

  it("keeps an odd trip id inside the path", () => {
    const href = signInForSeatsHref([{ tripId: "a/../b?c", seatNos: ["1A"] }]);
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl");
    expect(back).toBe("/trips/a%2F..%2Fb%3Fc/seats?seats=1A");
  });

  it("carries both legs and their seats for a round trip", () => {
    const href = signInForSeatsHref([
      { tripId: "A", seatNos: ["2C", "2D"] },
      { tripId: "B", seatNos: ["2A"] },
    ]);
    expect(href.startsWith("/login?callbackUrl=")).toBe(true);
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl");
    expect(back).toBe("/trips/A/seats?return=B&seats=2C,2D&returnSeats=2A");
    const params = new URL(back ?? "", "http://x.invalid").searchParams;
    expect(parseSeatList(params.get("seats") ?? undefined)).toEqual(["2C", "2D"]);
    expect(parseSeatList(params.get("returnSeats") ?? undefined)).toEqual(["2A"]);
  });
});
