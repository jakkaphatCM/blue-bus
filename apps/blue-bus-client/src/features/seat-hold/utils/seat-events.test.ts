import { describe, expect, it } from "vitest";
import { applySeatEvent, mergeSnapshot, parseSeatEvent } from "./seat-events";
import { seat, seatMap } from "./test-fixtures";

describe("applySeatEvent", () => {
  it("applies an event with a newer version", () => {
    const map = seatMap([seat("1A", "available", 2), seat("1B")]);
    const next = applySeatEvent(map, { seatNo: "1A", status: "held", version: 3 });
    expect(next.seats[0]).toMatchObject({
      seatNo: "1A",
      status: "held",
      version: 3,
      row: 1,
      col: 0,
    });
    expect(next.seats[1]).toBe(map.seats[1]);
    expect(map.seats[0]?.status).toBe("available");
  });

  it("ignores an event whose version is not newer", () => {
    const map = seatMap([seat("1A", "held", 3)]);
    expect(applySeatEvent(map, { seatNo: "1A", status: "available", version: 3 })).toBe(map);
    expect(applySeatEvent(map, { seatNo: "1A", status: "available", version: 2 })).toBe(map);
  });

  it("ignores an event for an unknown seat", () => {
    const map = seatMap();
    expect(applySeatEvent(map, { seatNo: "9Z", status: "held", version: 5 })).toBe(map);
  });
});

describe("mergeSnapshot", () => {
  it("mergeSnapshot keeps the live seat when its version is newer", () => {
    const live = seatMap([seat("1A", "held", 3), seat("1B", "available", 1)]);
    const stale = {
      ...seatMap([seat("1A", "available", 2), seat("1B", "booked", 4)]),
      bookable: false,
    };
    const merged = mergeSnapshot(live, stale);
    expect(merged.seats).toEqual([seat("1A", "held", 3), seat("1B", "booked", 4)]);
    expect(merged.bookable).toBe(false);
  });

  it("takes the snapshot seat on an equal version (deadline expiry is never announced)", () => {
    const live = seatMap([seat("1A", "held", 3)]);
    const next = seatMap([seat("1A", "available", 3)]);
    expect(mergeSnapshot(live, next).seats[0]?.status).toBe("available");
  });

  it("returns the snapshot as is when there is no live map", () => {
    const next = seatMap();
    expect(mergeSnapshot(undefined, next)).toBe(next);
  });
});

describe("parseSeatEvent", () => {
  it("parses a seat event and rejects malformed data", () => {
    expect(parseSeatEvent('{"seatNo":"6B","status":"held","version":7}')).toEqual({
      seatNo: "6B",
      status: "held",
      version: 7,
    });
    expect(parseSeatEvent("not json")).toBeNull();
    expect(parseSeatEvent('{"seatNo":"6B","status":"gone","version":7}')).toBeNull();
    expect(parseSeatEvent('{"seatNo":"6B","status":"held"}')).toBeNull();
  });
});
