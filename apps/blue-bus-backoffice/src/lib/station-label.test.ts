import { describe, expect, it } from "vitest";
import { provinceName, routeLabel, stationLabel, stationName } from "./station-label";

const station = (
  nameTh: string,
  province: string,
  nameEn: string | null = null,
  provinceEn: string | null = null,
) => ({
  id: "x",
  nameTh,
  nameEn,
  province,
  provinceEn,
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

describe("provinceName and the English province in labels", () => {
  it("shows provinceEn in the en locale, Thai in th and when it is null", () => {
    const s = station("หมอชิต 2", "กรุงเทพมหานคร", "Mo Chit 2", "Bangkok");
    expect(provinceName(s, "en")).toBe("Bangkok");
    expect(provinceName(s, "th")).toBe("กรุงเทพมหานคร");
    expect(provinceName(station("ก", "เมืองพัทยา"), "en")).toBe("เมืองพัทยา");
    expect(provinceName({ ...s, provinceEn: "" }, "en")).toBe("กรุงเทพมหานคร");
    expect(stationLabel(s, "en")).toBe("Bangkok (Mo Chit 2)");
    expect(stationLabel(station("บขส. 3", "ขอนแก่น", null, "Khon Kaen"), "en")).toBe(
      "Khon Kaen (บขส. 3)",
    );
    expect(stationLabel(station("ก", "เมืองพัทยา", "A"), "en")).toBe("เมืองพัทยา (A)");
  });
});

describe("stationName", () => {
  it("is the bare name in the locale, falling back to nameTh", () => {
    expect(stationName(station("หมอชิต 2", "กรุงเทพมหานคร"))).toBe("หมอชิต 2");
    expect(stationName(station("หมอชิต 2", "Bangkok", "Mo Chit 2"), "en")).toBe("Mo Chit 2");
    expect(stationName(station("บขส. 3", "Khon Kaen"), "en")).toBe("บขส. 3");
  });
});
