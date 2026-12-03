import { describe, expect, it } from "vitest";
import type { Station } from "@/types/trip";
import { filterStations } from "./station-filter";

const MOCHIT: Station = {
  id: "s1",
  nameTh: "กรุงเทพฯ (หมอชิต 2)",
  nameEn: "Bangkok (Mo Chit 2)",
  province: "กรุงเทพมหานคร",
};
const ARCADE: Station = {
  id: "s2",
  nameTh: "เชียงใหม่ (อาเขต)",
  nameEn: "Chiang Mai (Arcade)",
  province: "เชียงใหม่",
};
const PATTAYA: Station = { id: "s3", nameTh: "พัทยา", nameEn: null, province: "ชลบุรี" };
const ALL = [MOCHIT, ARCADE, PATTAYA];

describe("filterStations", () => {
  it("keeps every station for an empty or blank query", () => {
    expect(filterStations(ALL, "")).toEqual(ALL);
    expect(filterStations(ALL, "   ")).toEqual(ALL);
  });

  it("matches a Thai substring of the name", () => {
    expect(filterStations(ALL, "หมอชิต")).toEqual([MOCHIT]);
  });

  it("matches the province", () => {
    expect(filterStations(ALL, "ชลบุรี")).toEqual([PATTAYA]);
  });

  it("matches the English name case-insensitively, ignoring spaces", () => {
    expect(filterStations(ALL, "chiangmai")).toEqual([ARCADE]);
    expect(filterStations(ALL, "MO CHIT")).toEqual([MOCHIT]);
  });

  it("returns nothing when no station matches", () => {
    expect(filterStations(ALL, "ภูเก็ต")).toEqual([]);
  });
});
