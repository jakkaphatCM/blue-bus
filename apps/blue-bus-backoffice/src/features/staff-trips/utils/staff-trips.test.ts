import { describe, expect, it } from "vitest";
import {
  filterByProvince,
  originProvinces,
  resolveProvince,
  showProvinceFilter,
} from "./staff-trips";
import { staffTrip } from "./test-staff-trip";

const bkk = staffTrip({ id: "a" });
const cnx = staffTrip({
  id: "b",
  origin: { id: "x", nameTh: "อาเขต", nameEn: null, province: "เชียงใหม่" },
});

describe("originProvinces", () => {
  it("lists each origin province once, sorted in Thai order", () => {
    expect(originProvinces([cnx, bkk, staffTrip({ id: "c" })])).toEqual(
      ["เชียงใหม่", "กรุงเทพมหานคร"].sort((a, b) => a.localeCompare(b, "th")),
    );
  });
});

describe("showProvinceFilter", () => {
  it("is on when today's list spans two origin provinces", () => {
    expect(showProvinceFilter([bkk, cnx])).toBe(true);
  });

  it("is off for one origin province, however many trips", () => {
    expect(showProvinceFilter([bkk, staffTrip({ id: "c" })])).toBe(false);
    expect(showProvinceFilter([])).toBe(false);
  });
});

describe("filterByProvince", () => {
  it("keeps the trips departing from the province, all when it is empty", () => {
    expect(filterByProvince([bkk, cnx], "เชียงใหม่")).toEqual([cnx]);
    expect(filterByProvince([bkk, cnx], "")).toEqual([bkk, cnx]);
  });
});

describe("resolveProvince", () => {
  it("falls back to all when the chosen province left the list", () => {
    expect(resolveProvince("เชียงใหม่", [bkk, cnx])).toBe("เชียงใหม่");
    expect(resolveProvince("เชียงใหม่", [bkk])).toBe("");
  });
});
