import { describe, expect, it } from "vitest";
import type { BusUsage } from "../types";
import { busesWithActiveSlots, filterUsage, sortUsage, summarizeUsage } from "./bus-usage";

function usage(
  plate: string,
  o: {
    type?: "standard" | "vip";
    status?: "active" | "inactive";
    slots?: boolean[];
  } = {},
): BusUsage {
  const slots = (o.slots ?? []).map((active, i) => ({
    id: `${plate}-${String(i)}`,
    route: {} as never,
    departureTime: "08:00",
    durationMinutes: 60,
    weekdays: [1],
    active,
  }));
  return {
    bus: {
      id: plate,
      plate,
      type: o.type ?? "standard",
      layout: "2-2",
      capacity: 40,
      status: o.status ?? "active",
      slotConflicts: null,
      tripConflicts: null,
    },
    slots,
    tripsPerWeek: slots.filter((s) => s.active).length,
  };
}

const all = [
  usage("10-1002 กรุงเทพมหานคร", { slots: [true] }),
  usage("11-1101 กรุงเทพมหานคร", { type: "vip", slots: [false] }),
  usage("10-1001 กรุงเทพมหานคร"),
  usage("10-1015 กรุงเทพมหานคร", { status: "inactive", slots: [true] }),
];

describe("summarizeUsage", () => {
  it("counts buses with an active slot, idle active buses and inactive buses", () => {
    expect(summarizeUsage(all)).toEqual({ total: 4, used: 1, idle: 2, inactive: 1 });
  });
  it("counts a bus with only switched-off slots as idle", () => {
    expect(summarizeUsage(all.slice(1, 2)).idle).toBe(1);
  });
  it("does not count an inactive bus as used", () => {
    expect(summarizeUsage(all.slice(3)).used).toBe(0);
  });
});

describe("sortUsage", () => {
  it("orders by plate with inactive buses last", () => {
    expect(sortUsage(all).map((u) => u.bus.plate.slice(0, 7))).toEqual([
      "10-1001",
      "10-1002",
      "11-1101",
      "10-1015",
    ]);
  });
  it("does not mutate its input", () => {
    const copy = [...all];
    sortUsage(all);
    expect(all).toEqual(copy);
  });
});

describe("filterUsage", () => {
  it("filters by type", () => {
    const r = filterUsage(all, { type: "vip", idleOnly: false, query: "" });
    expect(r.map((u) => u.bus.id)).toEqual(["11-1101 กรุงเทพมหานคร"]);
  });
  it("idleOnly keeps active buses without an active slot, not inactive ones", () => {
    const r = filterUsage(all, { type: "all", idleOnly: true, query: "" });
    expect(r.map((u) => u.bus.plate.slice(0, 7))).toEqual(["11-1101", "10-1001"]);
  });
  it("matches the plate ignoring spaces, hyphens and case", () => {
    const r = filterUsage(all, { type: "all", idleOnly: false, query: " 10 01 " });
    expect(r).toHaveLength(1);
    expect(filterUsage(all, { type: "all", idleOnly: false, query: "10-1002" })).toHaveLength(1);
  });
});

describe("busesWithActiveSlots", () => {
  it("ignores switched-off slots, like isIdle", () => {
    const set = busesWithActiveSlots([
      { active: true, bus: { id: "a" } },
      { active: false, bus: { id: "b" } },
    ]);
    expect([...set]).toEqual(["a"]);
  });
});
