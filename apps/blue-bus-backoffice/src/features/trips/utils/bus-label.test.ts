import { describe, expect, it } from "vitest";
import { busLabel, splitPlate } from "./bus-label";

describe("splitPlate", () => {
  it("splits at the first space", () => {
    expect(splitPlate("10-1003 กรุงเทพมหานคร")).toEqual({
      number: "10-1003",
      province: "กรุงเทพมหานคร",
    });
  });
  it("keeps a plate without a province whole", () => {
    expect(splitPlate("30-1234")).toEqual({ number: "30-1234", province: "" });
  });
});

describe("busLabel", () => {
  it("shows plate, type and capacity", () => {
    expect(busLabel({ plate: "10-1003 กรุงเทพมหานคร", type: "vip", capacity: 30 })).toBe(
      "10-1003 กรุงเทพมหานคร · VIP · 30 ที่นั่ง",
    );
    expect(busLabel({ plate: "30-1234", type: "standard", capacity: 40 })).toBe(
      "30-1234 · มาตรฐาน · 40 ที่นั่ง",
    );
  });
});
