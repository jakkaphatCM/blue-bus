import { describe, expect, it } from "vitest";
import { AISLE_AFTER_COL, seatLayout } from "./seat-layout";

describe("seatLayout", () => {
  it("builds 2-1 rows", () => {
    const seats = seatLayout("2-1", 8);
    expect(seats).toHaveLength(24);
    expect(seats[0]).toEqual({ seatNo: "1A", row: 1, col: 0 });
    expect(seats[24 - 1]?.seatNo).toBe("8C");
  });

  it("builds 2-2 rows", () => {
    const seats = seatLayout("2-2", 11);
    expect(seats).toHaveLength(44);
    expect(seats[43]).toEqual({ seatNo: "11D", row: 11, col: 3 });
  });

  it("rejects rows out of range", () => {
    expect(() => seatLayout("2-2", 0)).toThrow();
    expect(() => seatLayout("2-2", 16)).toThrow();
  });

  it("puts the aisle after the second seat", () => {
    expect(AISLE_AFTER_COL).toBe(1);
  });
});
