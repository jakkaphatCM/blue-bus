import { describe, expect, it } from "vitest";
import { staffTrip } from "./test-staff-trip";
import { groupByBangkokDay } from "./upcoming";

describe("groupByBangkokDay", () => {
  it("groups across a Bangkok midnight and keeps order", () => {
    const groups = groupByBangkokDay([
      staffTrip({ id: "a", departureAt: "2026-12-08T01:00:00Z" }),
      staffTrip({ id: "b", departureAt: "2026-12-08T16:59:00Z" }),
      staffTrip({ id: "c", departureAt: "2026-12-08T17:30:00Z" }),
    ]);
    expect(groups.map((g) => [g.date, g.trips.map((t) => t.id)])).toEqual([
      ["2026-12-08", ["a", "b"]],
      ["2026-12-09", ["c"]],
    ]);
  });

  it("returns nothing for no trips", () => {
    expect(groupByBangkokDay([])).toEqual([]);
  });
});
