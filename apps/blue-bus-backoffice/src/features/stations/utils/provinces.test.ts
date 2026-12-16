import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { PROVINCES, PROVINCES_EN, provinceLabel } from "./provinces";

// The Go list is the source of truth; the test reads the file, nothing imports across apps.
const goList = fileURLToPath(
  new URL("../../../../../blue-bus-api/shared/thaiprovince/provinces.json", import.meta.url),
);

describe("PROVINCES", () => {
  it("equals the API's province list, in the same order", () => {
    const expected: unknown = JSON.parse(readFileSync(goList, "utf8"));
    expect(PROVINCES).toEqual(expected);
  });

  it("has the 77 provinces once each", () => {
    expect(PROVINCES).toHaveLength(77);
    expect(new Set(PROVINCES).size).toBe(77);
  });
});

const goListEn = fileURLToPath(
  new URL("../../../../../blue-bus-api/shared/thaiprovince/provinces_en.json", import.meta.url),
);

describe("PROVINCES_EN", () => {
  it("equals the API's English list, in the same order as PROVINCES", () => {
    const expected: unknown = JSON.parse(readFileSync(goListEn, "utf8"));
    expect(PROVINCES_EN).toEqual(expected);
    expect(PROVINCES_EN).toHaveLength(PROVINCES.length);
  });
});

describe("provinceLabel", () => {
  it("names a province in the locale and keeps an unknown one as typed", () => {
    expect(provinceLabel("เชียงใหม่", "en")).toBe("Chiang Mai");
    expect(provinceLabel("เชียงใหม่", "th")).toBe("เชียงใหม่");
    expect(provinceLabel("เมืองพัทยา", "en")).toBe("เมืองพัทยา");
  });
});
