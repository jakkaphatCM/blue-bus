import { describe, expect, it } from "vitest";
import { seatRows } from "./seat-grid";
import { seat, seatMap } from "./test-fixtures";

describe("seatRows", () => {
  it("splits each row at the aisle and keeps a gap for a missing seat", () => {
    const map = {
      ...seatMap([seat("2A"), seat("1C"), seat("1A"), seat("1B"), seat("2C"), seat("2B")]),
      layout: "2-1" as const,
      rows: 2,
    };
    const rows = seatRows(map);
    expect(rows.map((r) => r.no)).toEqual([1, 2]);
    expect(rows[0]?.left.map((s) => s?.seatNo)).toEqual(["1A", "1B"]);
    expect(rows[0]?.right.map((s) => s?.seatNo)).toEqual(["1C"]);
    expect(rows[1]?.right.map((s) => s?.seatNo)).toEqual(["2C"]);

    const gap = seatRows({ ...map, seats: map.seats.filter((s) => s.seatNo !== "2B") });
    expect(gap[1]?.left.map((s) => s?.seatNo ?? null)).toEqual(["2A", null]);
  });
});
