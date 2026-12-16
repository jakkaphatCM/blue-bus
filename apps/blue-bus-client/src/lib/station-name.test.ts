import { describe, expect, it } from "vitest";
import type { Station } from "@/types/trip";
import { stationLabel, stationName } from "./station-name";

const MOCHIT: Station = {
  id: "s1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: "Bangkok",
};
const PHUKET: Station = {
  id: "s2",
  nameTh: "บขส. 2",
  nameEn: null,
  province: "ภูเก็ต",
  provinceEn: null,
};

describe("stationName", () => {
  it("uses the Thai name in Thai", () => {
    expect(stationName(MOCHIT, "th")).toBe("หมอชิต 2");
  });

  it("uses the English name in English, falling back to Thai", () => {
    expect(stationName(MOCHIT, "en")).toBe("Mo Chit 2");
    expect(stationName(PHUKET, "en")).toBe("บขส. 2");
  });
});

describe("stationLabel", () => {
  it("puts the province first and the station in brackets", () => {
    expect(stationLabel(MOCHIT, "th")).toBe("กรุงเทพมหานคร (หมอชิต 2)");
    expect(stationLabel(MOCHIT, "en")).toBe("Bangkok (Mo Chit 2)");
    expect(stationLabel({ ...MOCHIT, provinceEn: null }, "en")).toBe("กรุงเทพมหานคร (Mo Chit 2)");
    expect(stationLabel(PHUKET, "th")).toBe("ภูเก็ต (บขส. 2)");
  });
});
