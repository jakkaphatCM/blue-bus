import { describe, expect, it } from "vitest";
import type { AdminSeat, AdminSeatMap } from "../types";
import { seatRows } from "./seat-grid";

const seat = (row: number, col: number): AdminSeat => ({
  seatNo: `${String(row)}${"ABCD"[col] ?? "?"}`,
  row,
  col,
  state: "available",
  version: 1,
  pendingPayment: false,
  bookingReference: null,
});

function map(rows: number, aisleAfterCol: number, cols: number, skip = ""): AdminSeatMap {
  const seats: AdminSeat[] = [];
  for (let r = 1; r <= rows; r++)
    for (let c = 0; c < cols; c++) {
      const s = seat(r, c);
      if (s.seatNo !== skip) seats.push(s);
    }
  return { rows, aisleAfterCol, serverTime: "2026-12-07T01:00:00Z", seats };
}

describe("seatRows", () => {
  it("splits a 2+1 layout at the aisle, front to back", () => {
    const rows = seatRows(map(8, 1, 3));
    expect(rows).toHaveLength(8);
    expect(rows.map((r) => r.no)).toEqual([1, 2, 3, 4, 5, 6, 7, 8]);
    expect(rows[0]?.left).toHaveLength(2);
    expect(rows[0]?.right).toHaveLength(1);
    expect(rows[0]?.right[0]?.seatNo).toBe("1C");
  });

  it("splits a 2+2 layout evenly", () => {
    const rows = seatRows(map(2, 1, 4));
    expect(rows[1]?.left.map((s) => s?.seatNo)).toEqual(["2A", "2B"]);
    expect(rows[1]?.right.map((s) => s?.seatNo)).toEqual(["2C", "2D"]);
  });

  it("leaves null where the layout has no seat", () => {
    const rows = seatRows(map(3, 1, 3, "2B"));
    expect(rows[1]?.left[1]).toBeNull();
    expect(rows[1]?.left[0]?.seatNo).toBe("2A");
  });
});
