import { describe, expect, it } from "vitest";
import type { BusUpcomingTrip } from "../types";
import { busBlockCount, busBlockReasonKey, deleteBlockKey, splitUpcomingTrips } from "./bus-status";

const ref = { id: "s", nameTh: "ก", nameEn: "A", province: "p", provinceEn: null, address: "" };
const trip = (id: string, movable: boolean): BusUpcomingTrip => ({
  id,
  departureAt: "2026-01-01T00:00:00Z",
  origin: ref,
  destination: ref,
  booked: movable ? 0 : 2,
  movable,
});

describe("splitUpcomingTrips", () => {
  it("splits and keeps the order within each group", () => {
    const r = splitUpcomingTrips([
      trip("1", true),
      trip("2", false),
      trip("3", true),
      trip("4", false),
    ]);
    expect(r.booked.map((t) => t.id)).toEqual(["2", "4"]);
    expect(r.movable.map((t) => t.id)).toEqual(["1", "3"]);
  });
});

describe("block keys", () => {
  it("falls back to the unknown sentence", () => {
    expect(deleteBlockKey({ allowed: false, reason: null, tripCount: 0, scheduleCount: 0 })).toBe(
      "buses.blockReason.unknown",
    );
  });

  it("names the delete block", () => {
    expect(
      deleteBlockKey({ allowed: false, reason: "has_schedules", tripCount: 0, scheduleCount: 1 }),
    ).toBe("buses.blockReason.has_schedules");
    expect(
      deleteBlockKey({ allowed: true, reason: null, tripCount: 0, scheduleCount: 0 }),
    ).toBeNull();
  });

  it("uses the sentence without a count when the verdict counts 0", () => {
    expect(
      deleteBlockKey({ allowed: false, reason: "has_trips", tripCount: 0, scheduleCount: 0 }),
    ).toBe("buses.blockReason.has_trips_any");
  });
});

describe("busBlockReasonKey / busBlockCount", () => {
  const bus = {
    delete: { allowed: false, reason: "has_trips" as const, tripCount: 65, scheduleCount: 2 },
  };

  it("names a known reason in bus wording and counts it on the verdicts", () => {
    expect(busBlockReasonKey("has_trips", 65)).toBe("buses.blockReason.has_trips");
    expect(busBlockCount(bus, "has_trips")).toBe(65);
    expect(busBlockReasonKey("has_schedules", 2)).toBe("buses.blockReason.has_schedules");
    expect(busBlockCount(bus, "has_schedules")).toBe(2);
  });

  it("falls back to the generic sentence for an unknown or missing reason", () => {
    expect(busBlockReasonKey("home_station", 3)).toBe("buses.blockReason.unknown");
    expect(busBlockReasonKey(null, 0)).toBe("buses.blockReason.unknown");
    expect(busBlockCount(bus, null)).toBe(0);
  });

  it("drops the count from a known reason counted 0 (a stale bus)", () => {
    expect(busBlockReasonKey("has_trips", 0)).toBe("buses.blockReason.has_trips_any");
    expect(busBlockReasonKey("has_schedules", 0)).toBe("buses.blockReason.has_schedules_any");
  });
});
