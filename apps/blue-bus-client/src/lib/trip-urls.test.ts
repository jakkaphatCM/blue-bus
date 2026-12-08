import { describe, expect, it } from "vitest";
import { parseSeatList } from "@/features/seat-hold";
import { resultsHref, seatsHref, seatsHrefForLegs, type TripRef } from "./trip-urls";

const out: TripRef = {
  id: "OUT1",
  departureAt: "2026-12-11T21:00:00+07:00",
  origin: { id: "BKK" },
  destination: { id: "CNX" },
};
const ret: TripRef = {
  id: "RET1",
  departureAt: "2026-12-13T20:30:00+07:00",
  origin: { id: "CNX" },
  destination: { id: "BKK" },
};

describe("trip urls", () => {
  it("seatsHref is the one-leg seat map", () => {
    expect(seatsHref("A")).toBe("/trips/A/seats");
  });
  it("seatsHrefForLegs with one leg", () => {
    expect(seatsHrefForLegs(["A"])).toBe("/trips/A/seats");
  });
  it("seatsHrefForLegs with two legs and seats round-trips", () => {
    const href = seatsHrefForLegs(["A", "B"], { seats: ["2C", "2D"], returnSeats: ["2A"] });
    expect(href).toBe("/trips/A/seats?return=B&seats=2C%2C2D&returnSeats=2A");
    const params = new URL(href, "http://x").searchParams;
    expect(params.get("return")).toBe("B");
    expect(parseSeatList(params.get("seats") ?? undefined)).toEqual(["2C", "2D"]);
    expect(parseSeatList(params.get("returnSeats") ?? undefined)).toEqual(["2A"]);
  });
  it("resultsHref one-way has no return or out", () => {
    expect(resultsHref(out)).toBe("/trips?from=BKK&to=CNX&date=2026-12-11");
  });
  it("resultsHref round carries the return's Bangkok date and out", () => {
    const params = new URL(resultsHref(out, ret), "http://x").searchParams;
    expect(params.get("return")).toBe("2026-12-13");
    expect(params.get("out")).toBe("OUT1");
  });
});
