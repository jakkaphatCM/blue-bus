import { describe, expect, it } from "vitest";
import type { AdminBus, SlotConflict } from "../types";
import { closesPicker, pickerBuses, searchKeyAction } from "./bus-picker";

const conflict = { scheduleId: "x" } as SlotConflict;

function bus(id: string, plate: string, over: Partial<AdminBus> = {}): AdminBus {
  return {
    id,
    plate,
    type: "standard",
    layout: "2-2",
    capacity: 40,
    status: "active",
    slotConflicts: [],
    tripConflicts: null,
    ...over,
  };
}

const buses = [
  bus("c", "10-1018 กรุงเทพมหานคร"),
  bus("a", "10-1003 กรุงเทพมหานคร", { slotConflicts: [conflict] }),
  bus("v", "11-1104 กรุงเทพมหานคร", { type: "vip", capacity: 24 }),
  bus("b", "10-1007 กรุงเทพมหานคร"),
  bus("off", "10-1020 กรุงเทพมหานคร", { status: "inactive" }),
];

describe("pickerBuses", () => {
  it("lists active buses, free ones first by plate, busy ones apart", () => {
    const r = pickerBuses(buses, { type: "all", query: "" });
    expect(r.free.map((b) => b.id)).toEqual(["b", "c", "v"]);
    expect(r.busy.map((b) => b.id)).toEqual(["a"]);
  });
  it("puts the slot's current bus first among the free ones", () => {
    const r = pickerBuses(buses, { type: "all", query: "", currentBusId: "v" });
    expect(r.free.map((b) => b.id)).toEqual(["v", "b", "c"]);
  });
  it("filters by type", () => {
    const r = pickerBuses(buses, { type: "vip", query: "" });
    expect(r.free.map((b) => b.id)).toEqual(["v"]);
    expect(r.busy).toEqual([]);
  });
  it("searches the plate, ignoring spaces, hyphens and case", () => {
    expect(pickerBuses(buses, { type: "all", query: " 101 8" }).free.map((b) => b.id)).toEqual([
      "c",
    ]);
    expect(pickerBuses(buses, { type: "all", query: "10-1003" }).busy.map((b) => b.id)).toEqual([
      "a",
    ]);
    expect(pickerBuses(buses, { type: "all", query: "1104" }).free.map((b) => b.id)).toEqual(["v"]);
  });
  it("treats trip conflicts like slot conflicts, and no availability as free", () => {
    const tripBusy = bus("t", "10-1030 กรุงเทพมหานคร", {
      slotConflicts: null,
      tripConflicts: [{ tripId: "x" } as never],
    });
    const plain = bus("p", "10-1031 กรุงเทพมหานคร", { slotConflicts: null });
    const r = pickerBuses([tripBusy, plain], { type: "all", query: "" });
    expect(r.busy.map((b) => b.id)).toEqual(["t"]);
    expect(r.free.map((b) => b.id)).toEqual(["p"]);
  });
});

describe("closesPicker", () => {
  it("closes on a pointer click on a row", () => {
    expect(closesPicker({ kind: "click", detail: 1 })).toBe(true);
  });
  it("stays open while arrow keys move the choice", () => {
    // Chrome: an arrow key in a radio group fires a click with detail 0.
    expect(closesPicker({ kind: "click", detail: 0 })).toBe(false);
    expect(closesPicker({ kind: "key", key: "ArrowDown" })).toBe(false);
    expect(closesPicker({ kind: "key", key: "ArrowUp" })).toBe(false);
    expect(closesPicker({ kind: "key", key: " " })).toBe(false);
  });
  it("closes on Enter or Escape from the list", () => {
    expect(closesPicker({ kind: "key", key: "Enter" })).toBe(true);
    expect(closesPicker({ kind: "key", key: "Escape" })).toBe(true);
  });
});

describe("searchKeyAction", () => {
  it("swallows Enter, closes on Escape, ignores other keys", () => {
    expect(searchKeyAction("Enter")).toBe("swallow");
    expect(searchKeyAction("Escape")).toBe("close");
    expect(searchKeyAction("a")).toBe("none");
    expect(searchKeyAction("Enter", true)).toBe("none");
    expect(searchKeyAction("Escape", true)).toBe("none");
  });
});
