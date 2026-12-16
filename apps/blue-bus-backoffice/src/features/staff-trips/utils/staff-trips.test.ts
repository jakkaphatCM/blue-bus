import { describe, expect, it } from "vitest";
import {
  checkInOpen,
  filterByProvince,
  originProvinces,
  resolveProvince,
  showCheckInBar,
  showProvinceFilter,
} from "./staff-trips";
import { staffTrip } from "./test-staff-trip";

const bkk = staffTrip({ id: "a" });
const cnx = staffTrip({
  id: "b",
  origin: {
    id: "x",
    nameTh: "อาเขต",
    nameEn: null,
    province: "เชียงใหม่",
    provinceEn: null,
    address: "ถนนทดสอบ",
  },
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

describe("checkInOpen", () => {
  // The fixture opens check-in at 2026-12-06T23:00:00Z (06:00 Bangkok).
  const before = Date.parse("2026-12-06T22:59:59Z");
  const at = Date.parse("2026-12-06T23:00:00Z");

  it("opens a scheduled trip at checkInOpensAt", () => {
    expect(checkInOpen(staffTrip(), before)).toBe(false);
    expect(checkInOpen(staffTrip(), at)).toBe(true);
  });

  it("is never open on a departed, completed or cancelled trip", () => {
    for (const status of ["departed", "completed", "cancelled"] as const) {
      expect(checkInOpen(staffTrip({ status }), at)).toBe(false);
    }
  });
});

describe("showCheckInBar", () => {
  const before = Date.parse("2026-12-06T22:00:00Z");
  const after = Date.parse("2026-12-06T23:30:00Z");

  it("shows on an open window, even with nobody checked in", () => {
    expect(showCheckInBar(staffTrip({ checkedIn: 0 }), after)).toBe(true);
  });

  it("hides before the window while nobody has checked in", () => {
    expect(showCheckInBar(staffTrip({ checkedIn: 0 }), before)).toBe(false);
  });

  it("hides before the window even once someone has checked in", () => {
    expect(showCheckInBar(staffTrip({ checkedIn: 2 }), before)).toBe(false);
  });

  it("hides after departure, whatever the count", () => {
    for (const status of ["departed", "completed", "cancelled"] as const) {
      expect(showCheckInBar(staffTrip({ status, checkedIn: 12 }), after)).toBe(false);
    }
  });

  it("hides on a trip with no passengers", () => {
    expect(showCheckInBar(staffTrip({ checkedIn: 0, passengers: 0 }), after)).toBe(false);
  });
});
