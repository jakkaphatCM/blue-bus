import { describe, expect, it } from "vitest";
import type { Station } from "@/types/trip";
import { filterStations, sortStations } from "./station-filter";

const MOCHIT: Station = {
  id: "s1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
};
const EKKAMAI: Station = {
  id: "s4",
  nameTh: "เอกมัย",
  nameEn: "Ekkamai",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
};
const ARCADE: Station = {
  id: "s2",
  nameTh: "อาเขต",
  nameEn: "Arcade",
  province: "เชียงใหม่",
  provinceEn: null,
};
const PATTAYA: Station = {
  id: "s3",
  nameTh: "พัทยา",
  nameEn: null,
  province: "ชลบุรี",
  provinceEn: null,
};
const ALL = [MOCHIT, ARCADE, PATTAYA];

describe("filterStations", () => {
  it("keeps every station for an empty or blank query", () => {
    expect(filterStations(ALL, "")).toEqual(ALL);
    expect(filterStations(ALL, "   ")).toEqual(ALL);
  });

  it("matches a Thai substring of the name", () => {
    expect(filterStations(ALL, "หมอชิต")).toEqual([MOCHIT]);
  });

  it("matches the province, keeping every station in it", () => {
    expect(filterStations(ALL, "ชลบุรี")).toEqual([PATTAYA]);
    expect(filterStations([MOCHIT, EKKAMAI, ARCADE], "กรุงเทพ")).toEqual([MOCHIT, EKKAMAI]);
  });

  it("matches the English name case-insensitively, ignoring spaces", () => {
    expect(filterStations(ALL, "arc")).toEqual([ARCADE]);
    expect(filterStations(ALL, "MO CHIT")).toEqual([MOCHIT]);
  });

  it("returns nothing when no station matches", () => {
    expect(filterStations(ALL, "ภูเก็ต")).toEqual([]);
  });
});

describe("sortStations", () => {
  it("orders by province, then by station name", () => {
    const sorted = sortStations([ARCADE, PATTAYA, MOCHIT, EKKAMAI], "th");
    expect(sorted.map((s) => s.id)).toEqual([MOCHIT.id, EKKAMAI.id, PATTAYA.id, ARCADE.id]);
  });

  it("orders stations within a province by the name shown in the UI language", () => {
    expect(sortStations([MOCHIT, EKKAMAI], "en").map((s) => s.id)).toEqual([EKKAMAI.id, MOCHIT.id]);
  });

  it("does not reorder the input array", () => {
    const input = [ARCADE, MOCHIT];
    sortStations(input, "th");
    expect(input).toEqual([ARCADE, MOCHIT]);
  });
});
