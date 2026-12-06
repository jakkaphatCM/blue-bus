import { describe, expect, it } from "vitest";
import { busLabel, splitPlate } from "./bus-label";
import { tEn, tTh } from "./test-translate";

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
  it("shows plate, type and seats in Thai", () => {
    expect(busLabel({ plate: "10-1003 กรุงเทพมหานคร", type: "standard", capacity: 40 }, tTh)).toBe(
      "10-1003 กรุงเทพมหานคร · มาตรฐาน · 40 ที่",
    );
    expect(busLabel({ plate: "30-1234", type: "vip", capacity: 30 }, tTh)).toBe(
      "30-1234 · VIP · 30 ที่",
    );
  });
  it("shows them in English", () => {
    expect(busLabel({ plate: "10-1003 กรุงเทพมหานคร", type: "standard", capacity: 40 }, tEn)).toBe(
      "10-1003 กรุงเทพมหานคร · Standard · 40 seats",
    );
  });
});
