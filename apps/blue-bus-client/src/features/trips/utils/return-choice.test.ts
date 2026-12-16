import { describe, expect, it } from "vitest";
import type { TripSummary } from "@/types/trip";
import { hasSelectableReturn, returnCardState, selectedReturn } from "./return-choice";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};
function trip(over: Partial<TripSummary>): TripSummary {
  return {
    id: "T",
    departureAt: "2026-12-13T08:00:00+07:00",
    arrivalAt: "2026-12-13T17:30:00+07:00",
    price: "650.00",
    busType: "standard",
    layout: "2-2",
    origin: station,
    destination: station,
    seatsLeft: 10,
    capacity: 32,
    ...over,
  };
}
const out = trip({
  departureAt: "2026-12-11T21:00:00+07:00",
  arrivalAt: "2026-12-12T06:30:00+07:00",
});
const early = trip({ departureAt: "2026-12-12T06:00:00+07:00" });

describe("returnCardState", () => {
  it("reads beforeArrival even when also full (Decision 1)", () => {
    expect(returnCardState(out, { ...early, seatsLeft: 0 })).toBe("beforeArrival");
  });
  it("reads full when only full", () => {
    expect(returnCardState(out, trip({ seatsLeft: 0 }))).toBe("full");
  });
  it("is selectable otherwise", () => {
    expect(returnCardState(out, trip({}))).toBe("selectable");
  });
});

describe("hasSelectableReturn", () => {
  it("is false for none, all full, and all before arrival", () => {
    expect(hasSelectableReturn(out, [])).toBe(false);
    expect(hasSelectableReturn(out, [trip({ seatsLeft: 0 })])).toBe(false);
    expect(hasSelectableReturn(out, [early])).toBe(false);
  });
  it("is true when one card is selectable", () => {
    expect(hasSelectableReturn(out, [early, trip({})])).toBe(true);
  });
});

describe("selectedReturn", () => {
  const free = trip({ id: "R1" });
  it("is the chosen card while it is selectable", () => {
    expect(selectedReturn(out, [early, free], "R1")).toBe(free);
  });
  it("drops a chosen card that turned full or departs before arrival", () => {
    expect(selectedReturn(out, [{ ...free, seatsLeft: 0 }], "R1")).toBeNull();
    expect(selectedReturn(out, [{ ...early, id: "R1" }], "R1")).toBeNull();
  });
  it("is null with no choice or a card no longer listed", () => {
    expect(selectedReturn(out, [free], null)).toBeNull();
    expect(selectedReturn(out, [free], "R9")).toBeNull();
  });
});

describe("selectedReturn on the filtered list", () => {
  const free = trip({ id: "R1" });
  const other = trip({ id: "R2" });
  it("is null while a filter hides the chosen card, and the card again once shown", () => {
    expect(selectedReturn(out, [other], "R1")).toBeNull();
    expect(selectedReturn(out, [other, free], "R1")).toBe(free);
  });
});
