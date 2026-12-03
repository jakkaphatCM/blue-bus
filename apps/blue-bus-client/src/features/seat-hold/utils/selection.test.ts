import { describe, expect, it } from "vitest";
import { preselect, reconcile, startingSeats, toggleSeat } from "./selection";
import { seat, seatMap } from "./test-fixtures";

const NONE = new Set<string>();

describe("toggleSeat", () => {
  it("selects up to pax seats and rejects one more as full", () => {
    let r = toggleSeat({ seatNos: [] }, seat("1A"), 2, NONE);
    r = toggleSeat(r.selection, seat("1B"), 2, NONE);
    expect(r).toEqual({ selection: { seatNos: ["1A", "1B"] } });
    const full = toggleSeat(r.selection, seat("1C"), 2, NONE);
    expect(full.rejected).toBe("full");
    expect(full.selection).toBe(r.selection);
    expect(toggleSeat(r.selection, seat("1A"), 2, NONE)).toEqual({
      selection: { seatNos: ["1B"] },
    });
  });

  it("refuses held, booked and blocked seats unless they are the user's own", () => {
    const sel = { seatNos: [] };
    for (const status of ["held", "booked", "blocked"] as const) {
      expect(toggleSeat(sel, seat("1A", status), 2, NONE)).toEqual({
        selection: sel,
        rejected: "unavailable",
      });
    }
    expect(toggleSeat(sel, seat("1A", "held"), 2, new Set(["1A"]))).toEqual({
      selection: { seatNos: ["1A"] },
    });
  });
});

describe("reconcile", () => {
  it("reconcile drops a selected seat that became held and reports it", () => {
    const map = seatMap([seat("1A"), seat("1B", "held", 1), seat("1C", "held", 1)]);
    const r = reconcile({ seatNos: ["1A", "1B", "1C"] }, map, new Set(["1C"]));
    expect(r).toEqual({ selection: { seatNos: ["1A", "1C"] }, lost: ["1B"] });
  });

  it("returns the same selection when nothing was lost", () => {
    const sel = { seatNos: ["1A"] };
    const r = reconcile(sel, seatMap(), NONE);
    expect(r.selection).toBe(sel);
    expect(r.lost).toEqual([]);
  });
});

describe("preselect", () => {
  it("preselect keeps only seats still selectable, capped at pax", () => {
    const map = seatMap([seat("1A"), seat("1B", "booked"), seat("1C", "held"), seat("1D")]);
    expect(preselect(["1B", "1A", "1A", "9Z", "1C", "1D"], map, 1, NONE)).toEqual({
      seatNos: ["1A"],
    });
    expect(preselect(["1B", "1A", "1C", "1D"], map, 3, new Set(["1C"]))).toEqual({
      seatNos: ["1A", "1C", "1D"],
    });
  });

  it("starts from the url seats, else from the user's own held seats", () => {
    expect(startingSeats(["6A"], new Set(["1A", "1B"]))).toEqual(["6A"]);
    expect(startingSeats([], new Set(["1A", "1B"]))).toEqual(["1A", "1B"]);
    expect(startingSeats([], NONE)).toEqual([]);
  });
});
