import { describe, expect, it } from "vitest";
import { fitReturnToOutbound, initialTab, legsTotal } from "./round-trip-selection";

describe("fitReturnToOutbound", () => {
  it("clears the return when it has more seats than the outbound", () => {
    expect(fitReturnToOutbound({ seatNos: ["2A", "2B"] }, 1)).toEqual({
      selection: { seatNos: [] },
      cleared: true,
    });
  });

  it("keeps a return with fewer seats than the outbound", () => {
    const ret = { seatNos: ["2A"] };
    const r = fitReturnToOutbound(ret, 2);
    expect(r.selection).toBe(ret);
    expect(r.cleared).toBe(false);
  });

  it("keeps a return with as many seats as the outbound", () => {
    const ret = { seatNos: ["2A", "2B"] };
    expect(fitReturnToOutbound(ret, 2)).toEqual({ selection: ret, cleared: false });
  });

  it("does not report clearing an empty return", () => {
    expect(fitReturnToOutbound({ seatNos: [] }, 0).cleared).toBe(false);
  });
});

describe("legsTotal", () => {
  it("sums every leg's price times its seat count", () => {
    expect(
      legsTotal([
        { price: "850.00", count: 2 },
        { price: "850.00", count: 1 },
      ]),
    ).toBe("2550.00");
  });

  it("is zero with nothing picked", () => {
    expect(legsTotal([{ price: "550.00", count: 0 }])).toBe("0.00");
    expect(legsTotal([])).toBe("0.00");
  });

  it("adds satang without float error", () => {
    expect(
      legsTotal([
        { price: "0.10", count: 1 },
        { price: "0.20", count: 1 },
      ]),
    ).toBe("0.30");
  });
});

describe("initialTab", () => {
  it("opens on the return when it has fewer seats than the outbound", () => {
    expect(initialTab({ seats: ["2C", "2D"], returnSeats: ["2A"] })).toBe(1);
    expect(initialTab({ seats: ["2C"], returnSeats: [] })).toBe(1);
  });

  it("opens on the outbound with no seats in the url", () => {
    expect(initialTab({ seats: [], returnSeats: [] })).toBe(0);
    expect(initialTab({ seats: [], returnSeats: ["2A"] })).toBe(0);
  });

  it("opens on the outbound when the return is complete", () => {
    expect(initialTab({ seats: ["2C"], returnSeats: ["2A"] })).toBe(0);
  });
});
