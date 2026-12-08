import { describe, expect, it } from "vitest";
import {
  fitReturnToOutbound,
  initialTab,
  legShortfall,
  needNotice,
  legsTotal,
  legTabStates,
  returnMax,
} from "./round-trip-selection";

describe("fitReturnToOutbound", () => {
  const two = { seatNos: ["2A", "2B"] };

  it("clears the return when the user drops outbound seats below it", () => {
    expect(fitReturnToOutbound(two, { cause: "toggle", from: 2, to: 1 })).toEqual({
      selection: { seatNos: [] },
      cleared: true,
    });
  });

  it("keeps the return when a loss leaves the outbound below it (Decision 3)", () => {
    const r = fitReturnToOutbound(two, { cause: "loss", from: 2, to: 1 });
    expect(r.selection).toBe(two);
    expect(r.cleared).toBe(false);
  });

  it("keeps the return when the user adds outbound seats, even still below it", () => {
    const three = { seatNos: ["2A", "2B", "3A"] };
    expect(fitReturnToOutbound(three, { cause: "toggle", from: 1, to: 2 }).cleared).toBe(false);
  });

  it("keeps a return with as many or fewer seats than the outbound", () => {
    expect(fitReturnToOutbound(two, { cause: "toggle", from: 3, to: 2 })).toEqual({
      selection: two,
      cleared: false,
    });
    expect(fitReturnToOutbound({ seatNos: ["2A"] }, { cause: "toggle", from: 3, to: 2 })).toEqual({
      selection: { seatNos: ["2A"] },
      cleared: false,
    });
  });

  it("does not report clearing an empty return", () => {
    expect(fitReturnToOutbound({ seatNos: [] }, { cause: "toggle", from: 1, to: 0 }).cleared).toBe(
      false,
    );
  });
});

describe("returnMax", () => {
  const out = (over: Partial<Parameters<typeof returnMax>[0]>) =>
    returnMax({ synced: true, count: 0, initialCount: 0, ownCount: 0, ...over });

  it("is the outbound count once the outbound has synced, 0 included", () => {
    expect(out({ count: 2, initialCount: 4 })).toBe(2);
    expect(out({ count: 0, initialCount: 3 })).toBe(0);
  });

  it("falls back to the url's seat count, then the cap, before the outbound syncs", () => {
    expect(out({ synced: false, initialCount: 3 })).toBe(3);
    expect(out({ synced: false })).toBe(6);
  });

  it("lets a late hold preselect the return: an empty outbound caps it by its own seats", () => {
    // Both maps synced, then the hold arrives: the outbound preselects its
    // own seats in this render while its count still reads 0.
    expect(out({ count: 0, ownCount: 2 })).toBe(2);
    // Once the outbound has picks, its count rules again.
    expect(out({ count: 1, ownCount: 2 })).toBe(1);
  });
});

describe("legShortfall", () => {
  it("asks for return seats while the return has fewer", () => {
    expect(legShortfall(2, 1)).toEqual({ leg: "return", more: 1 });
  });

  it("asks for outbound seats after a loss left the outbound with fewer", () => {
    expect(legShortfall(1, 2)).toEqual({ leg: "outbound", more: 1 });
    expect(legShortfall(0, 2)).toEqual({ leg: "outbound", more: 2 });
  });

  it("asks for nothing when the legs match or nothing is picked", () => {
    expect(legShortfall(2, 2)).toBeNull();
    expect(legShortfall(0, 0)).toBeNull();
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

describe("legTabStates", () => {
  const leg = (seatNos: string[], lost: string[] = []) => ({ seatNos, lost });

  it("counts the return against the outbound and ticks only finished hidden legs", () => {
    const [out, ret] = legTabStates(1, [leg(["2C", "2D"]), leg(["2A"])]);
    expect(out).toEqual({ count: 2, done: true, flagged: false, seats: ["2C", "2D"] });
    expect(ret).toEqual({ count: 1, of: 2, over: false, done: false, flagged: false, seats: [] });
  });

  it("asks for more on the return when the outbound grows", () => {
    const before = legTabStates(0, [leg(["2C"]), leg(["2A"])]);
    expect(before[1]).toMatchObject({ count: 1, of: 1, done: true, seats: ["2A"] });
    const after = legTabStates(0, [leg(["2C", "2D"]), leg(["2A"])]);
    expect(after[1]).toMatchObject({ count: 1, of: 2, done: false, seats: [] });
  });

  it("never ticks the open tab, nor a return before the outbound has seats", () => {
    const [out, ret] = legTabStates(0, [leg(["2C"]), leg([])]);
    expect(out.done).toBe(false);
    expect(legTabStates(0, [leg([]), leg([])])[1]).toMatchObject({ of: 0, done: false });
    expect(ret.done).toBe(false);
  });

  it("flags a hidden leg that lost a seat, not the open one", () => {
    const states = legTabStates(1, [leg(["2C"], ["2D"]), leg(["2A"], ["2B"])]);
    expect(states[0].flagged).toBe(true);
    expect(states[1].flagged).toBe(false);
  });

  it("marks a return with more seats than the outbound, and ticks neither leg", () => {
    const [out, ret] = legTabStates(1, [leg(["2C"], ["2D"]), leg(["2A", "2B"])]);
    expect(out).toMatchObject({ count: 1, done: false, seats: [] });
    const hidden = legTabStates(0, [leg(["2C"]), leg(["2A", "2B"])])[1];
    expect(ret).toMatchObject({ count: 2, of: 1, over: true, done: false });
    expect(hidden).toMatchObject({ over: true, done: false, seats: [] });
  });
});

describe("needNotice", () => {
  it("asks for the missing return seats", () => {
    expect(needNotice(2, 1, false)).toEqual({ leg: "return", more: 1 });
    expect(needNotice(1, 2, false)).toEqual({ leg: "outbound", more: 1 });
  });
  it("stays quiet while the taken-seats error shows (R11)", () => {
    expect(needNotice(2, 1, true)).toBeNull();
    expect(needNotice(1, 2, true)).toBeNull();
  });
  it("is null when the legs match", () => {
    expect(needNotice(2, 2, false)).toBeNull();
  });
});
