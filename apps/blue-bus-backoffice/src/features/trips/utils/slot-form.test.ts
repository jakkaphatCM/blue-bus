import { describe, expect, it } from "vitest";
import type { Schedule } from "../types";
import { slotFieldOf, slotFormDefaults, slotFormSchema, toScheduleInput } from "./slot-form";

const schedule = {
  id: "sch1",
  departureTime: "21:00",
  arrivalTime: "06:30",
  durationMinutes: 570,
  weekdays: [1, 2, 3, 4, 5, 6, 7],
  bus: {
    id: "b1",
    plate: "10-1003 กรุงเทพมหานคร",
    type: "standard",
    capacity: 40,
    status: "active",
  },
  price: "620.00",
  active: true,
} as Schedule;

const valid = {
  departureTime: "09:00",
  arrivalTime: "18:30",
  weekdays: [5, 1, 3],
  busId: "b1",
  price: "850",
  active: true,
};

function codes(values: unknown): Record<string, string | undefined> {
  const r = slotFormSchema.safeParse(values);
  if (r.success) return {};
  return Object.fromEntries(r.error.issues.map((i) => [String(i.path[0]), i.message]));
}

describe("slotFormDefaults", () => {
  it("starts an add form empty and active", () => {
    expect(slotFormDefaults()).toEqual({
      departureTime: "",
      arrivalTime: "",
      weekdays: [],
      busId: "",
      price: "",
      active: true,
    });
  });
  it("fills an edit form from the slot", () => {
    expect(slotFormDefaults(schedule)).toEqual({
      departureTime: "21:00",
      arrivalTime: "06:30",
      weekdays: [1, 2, 3, 4, 5, 6, 7],
      busId: "b1",
      price: "620.00",
      active: true,
    });
  });
});

describe("slotFormSchema", () => {
  it("accepts a valid slot and computes the duration", () => {
    const r = slotFormSchema.parse(valid);
    expect(r.durationMinutes).toBe(570);
    expect(r.weekdays).toEqual([1, 3, 5]);
    expect(r.price).toBe("850");
  });
  it("crosses midnight when arrival is earlier than departure", () => {
    expect(
      slotFormSchema.parse({ ...valid, departureTime: "21:00", arrivalTime: "06:30" })
        .durationMinutes,
    ).toBe(570);
  });
  it("requires every field", () => {
    expect(
      codes({ ...valid, departureTime: "", arrivalTime: "", weekdays: [], busId: "", price: "" }),
    ).toEqual({
      departureTime: "REQUIRED",
      arrivalTime: "REQUIRED",
      weekdays: "REQUIRED",
      busId: "REQUIRED",
      price: "REQUIRED",
    });
  });
  it("refuses an arrival equal to departure", () => {
    expect(codes({ ...valid, arrivalTime: "09:00" })).toEqual({ arrivalTime: "SAME_TIME" });
  });
  it("refuses malformed times", () => {
    expect(codes({ ...valid, departureTime: "24:00" })).toEqual({ departureTime: "INVALID_VALUE" });
  });
  it("refuses a price that is zero, negative, has 3 decimals or does not fit numeric(10,2)", () => {
    for (const price of ["0", "0.00", "-5", "1.234", "123456789", "abc"]) {
      expect(codes({ ...valid, price }), price).toEqual({ price: "INVALID_PRICE" });
    }
    expect(codes({ ...valid, price: " 12.5 " })).toEqual({});
  });
});

describe("toScheduleInput", () => {
  it("builds the API body, with the route only on create", () => {
    const parsed = slotFormSchema.parse({ ...valid, price: " 12.5 " });
    expect(toScheduleInput(parsed, "r1")).toEqual({
      routeId: "r1",
      departureTime: "09:00",
      durationMinutes: 570,
      weekdays: [1, 3, 5],
      busId: "b1",
      price: "12.5",
      active: true,
    });
    expect(toScheduleInput(parsed)).not.toHaveProperty("routeId");
  });
});

describe("slotFieldOf", () => {
  it("maps API fields onto form fields", () => {
    expect(slotFieldOf("durationMinutes")).toBe("arrivalTime");
    expect(slotFieldOf("busId")).toBe("busId");
    expect(slotFieldOf("price")).toBe("price");
    expect(slotFieldOf("routeId")).toBeNull();
    expect(slotFieldOf("active")).toBeNull();
  });
});
