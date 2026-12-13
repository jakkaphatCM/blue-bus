import { describe, expect, it } from "vitest";
import { routeLabel, stationLabel, stationName } from "./station-label";

const station = (nameTh: string, province: string, nameEn: string | null = null) => ({
  id: "x",
  nameTh,
  nameEn,
  province,
  address: "ถนนกำแพงเพชร 2",
});

describe("stationLabel", () => {
  it("puts the name in brackets after the province", () => {
    expect(stationLabel(station("หมอชิต 2", "กรุงเทพมหานคร"))).toBe("กรุงเทพมหานคร (หมอชิต 2)");
  });
  it("uses nameEn in the en locale and falls back to nameTh", () => {
    expect(stationLabel(station("หมอชิต 2", "Bangkok", "Mo Chit 2"), "en")).toBe(
      "Bangkok (Mo Chit 2)",
    );
    expect(stationLabel(station("บขส. 3", "Khon Kaen"), "en")).toBe("Khon Kaen (บขส. 3)");
  });
  it("routeLabel joins origin and destination", () => {
    expect(routeLabel(station("หมอชิต 2", "กรุงเทพมหานคร"), station("บขส. 3", "ขอนแก่น"))).toBe(
      "กรุงเทพมหานคร (หมอชิต 2) → ขอนแก่น (บขส. 3)",
    );
  });
});

describe("stationName", () => {
  it("is the bare name in the locale, falling back to nameTh", () => {
    expect(stationName(station("หมอชิต 2", "กรุงเทพมหานคร"))).toBe("หมอชิต 2");
    expect(stationName(station("หมอชิต 2", "Bangkok", "Mo Chit 2"), "en")).toBe("Mo Chit 2");
    expect(stationName(station("บขส. 3", "Khon Kaen"), "en")).toBe("บขส. 3");
  });
});
