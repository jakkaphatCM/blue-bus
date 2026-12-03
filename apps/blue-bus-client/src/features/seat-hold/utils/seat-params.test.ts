import { describe, expect, it } from "vitest";
import { parsePax, parseSeatList, seatsHref, signInForSeatsHref } from "./seat-params";

describe("parsePax", () => {
  it("clamps the passenger count to 1–6 and defaults to 1", () => {
    expect(parsePax("3")).toBe(3);
    expect(parsePax("0")).toBe(1);
    expect(parsePax("9")).toBe(6);
    expect(parsePax("abc")).toBe(1);
    expect(parsePax(undefined)).toBe(1);
    expect(parsePax("2.7")).toBe(2);
  });
});

describe("parseSeatList", () => {
  it("reads a comma list of seat numbers, dropping junk and repeats", () => {
    expect(parseSeatList("6A, 6b,,6A,<x>,15D")).toEqual(["6A", "6B", "15D"]);
    expect(parseSeatList(undefined)).toEqual([]);
  });
});

describe("seatsHref", () => {
  it("links to the trip's seat map for the passenger count", () => {
    expect(seatsHref("T1", 2)).toBe("/trips/T1/seats?pax=2");
  });
});

describe("signInForSeatsHref", () => {
  it("sends a signed-out visitor to sign in and back to the same seats", () => {
    const href = signInForSeatsHref("T1", 2, ["6A", "6B"]);
    expect(href).toBe("/login?callbackUrl=%2Ftrips%2FT1%2Fseats%3Fpax%3D2%26seats%3D6A%2C6B");
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl");
    expect(back).toBe("/trips/T1/seats?pax=2&seats=6A,6B");
  });

  it("keeps an odd trip id inside the path", () => {
    const href = signInForSeatsHref("a/../b?c", 1, ["1A"]);
    const back = new URL(href, "http://x.invalid").searchParams.get("callbackUrl");
    expect(back).toBe("/trips/a%2F..%2Fb%3Fc/seats?pax=1&seats=1A");
  });
});
