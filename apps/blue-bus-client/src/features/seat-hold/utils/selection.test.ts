import { describe, expect, it } from "vitest";
import {
  MAX_SEATS_PER_BOOKING,
  preselect,
  reconcile,
  isLimitBlocked,
  startingSeats,
  toggleSeat,
} from "./selection";
import { seat, seatMap } from "./test-fixtures";

const NONE = new Set<string>();

describe("isLimitBlocked", () => {
  const six = { seatNos: ["1A", "1B", "1C", "1D", "2A", "2B"] };

  it("blocks free, unpicked seats only once 6 are picked", () => {
    expect(isLimitBlocked(six, seat("3A"), NONE)).toBe(true);
    expect(isLimitBlocked({ seatNos: six.seatNos.slice(1) }, seat("3A"), NONE)).toBe(false);
  });

  it("never blocks a picked seat (it can be dropped) or an unselectable one", () => {
    expect(isLimitBlocked(six, seat("1A"), NONE)).toBe(false);
    expect(isLimitBlocked(six, seat("3A", "booked"), NONE)).toBe(false);
    expect(isLimitBlocked(six, seat("3A", "held"), new Set(["3A"]))).toBe(true);
  });
});

describe("toggleSeat", () => {
  it("selects up to 6 seats (the booking maximum) and rejects a 7th as full", () => {
    const seven = ["1A", "1B", "1C", "1D", "2A", "2B", "2C"];
    let sel = { seatNos: [] as string[] };
    for (const n of seven.slice(0, MAX_SEATS_PER_BOOKING)) {
      const r = toggleSeat(sel, seat(n), NONE);
      expect(r.rejected).toBeUndefined();
      sel = r.selection;
    }
    expect(sel.seatNos).toEqual(seven.slice(0, 6));
    const full = toggleSeat(sel, seat("2C"), NONE);
    expect(full.rejected).toBe("full");
    expect(full.selection).toBe(sel);
    expect(toggleSeat(sel, seat("1A"), NONE)).toEqual({
      selection: { seatNos: ["1B", "1C", "1D", "2A", "2B"] },
    });
  });

  it("selects a single seat: one seat is one passenger", () => {
    expect(toggleSeat({ seatNos: [] }, seat("1A"), NONE)).toEqual({
      selection: { seatNos: ["1A"] },
    });
  });

  it("refuses held, booked and blocked seats unless they are the user's own", () => {
    const sel = { seatNos: [] };
    for (const status of ["held", "booked", "blocked"] as const) {
      expect(toggleSeat(sel, seat("1A", status), NONE)).toEqual({
        selection: sel,
        rejected: "unavailable",
      });
    }
    expect(toggleSeat(sel, seat("1A", "held"), new Set(["1A"]))).toEqual({
      selection: { seatNos: ["1A"] },
    });
  });
});

describe("per-leg cap (max)", () => {
  it("toggleSeat with max 2 rejects a 3rd seat as full", () => {
    const sel = { seatNos: ["1A", "1B"] };
    const r = toggleSeat(sel, seat("1C"), NONE, 2);
    expect(r.rejected).toBe("full");
    expect(r.selection).toBe(sel);
    expect(toggleSeat({ seatNos: ["1A"] }, seat("1C"), NONE, 2)).toEqual({
      selection: { seatNos: ["1A", "1C"] },
    });
  });

  it("isLimitBlocked honours max", () => {
    const two = { seatNos: ["1A", "1B"] };
    expect(isLimitBlocked(two, seat("1C"), NONE, 2)).toBe(true);
    expect(isLimitBlocked(two, seat("1C"), NONE, 3)).toBe(false);
    expect(isLimitBlocked(two, seat("1C"), NONE)).toBe(false);
  });

  it("preselect keeps at most max seats", () => {
    const map = seatMap();
    expect(preselect(["1A", "1B", "1C", "1D"], map, NONE, 2)).toEqual({ seatNos: ["1A", "1B"] });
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
  it("preselect keeps only seats still selectable, without repeats", () => {
    const map = seatMap([seat("1A"), seat("1B", "booked"), seat("1C", "held"), seat("1D")]);
    expect(preselect(["1B", "1A", "1A", "9Z", "1C", "1D"], map, NONE)).toEqual({
      seatNos: ["1A", "1D"],
    });
    expect(preselect(["1B", "1A", "1C", "1D"], map, new Set(["1C"]))).toEqual({
      seatNos: ["1A", "1C", "1D"],
    });
  });

  it("preselect caps at 6 seats", () => {
    const nos = ["1A", "1B", "1C", "1D", "2A", "2B", "2C", "2D"];
    const map = seatMap(nos.map((n) => seat(n)));
    expect(preselect(nos, map, NONE)).toEqual({ seatNos: nos.slice(0, MAX_SEATS_PER_BOOKING) });
  });

  it("starts from the url seats, else from the user's own held seats", () => {
    expect(startingSeats(["6A"], new Set(["1A", "1B"]))).toEqual(["6A"]);
    expect(startingSeats([], new Set(["1A", "1B"]))).toEqual(["1A", "1B"]);
    expect(startingSeats([], NONE)).toEqual([]);
  });
});
