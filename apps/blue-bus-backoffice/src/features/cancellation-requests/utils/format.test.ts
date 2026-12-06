import { describe, expect, it } from "vitest";
import {
  formatDateTime,
  formatDepartureTime,
  formatMonthYear,
  routeLabel,
  stationLabel,
} from "./format";

const station = (nameTh: string, province: string, nameEn: string | null = null) => ({
  id: "x",
  nameTh,
  nameEn,
  province,
});

describe("formatDepartureTime", () => {
  it("shows the Bangkok weekday, date and time", () => {
    // 13:00Z is 20:00 in Bangkok; 2026-12-07 is a Monday.
    expect(formatDepartureTime("2026-12-07T13:00:00Z")).toBe("จ. 7 ธ.ค. 20:00");
  });
  it("honours the en locale", () => {
    expect(formatDepartureTime("2026-12-07T13:00:00Z", "en")).toBe("Mon 7 Dec 20:00");
  });
  it("rolls the date over at the Bangkok midnight", () => {
    expect(formatDepartureTime("2026-12-07T18:30:00Z")).toBe("อ. 8 ธ.ค. 01:30");
  });
});

describe("formatDateTime", () => {
  it("shows date and time without the weekday", () => {
    expect(formatDateTime("2026-12-06T06:02:00Z")).toBe("6 ธ.ค. 13:02");
  });
  it("honours the en locale", () => {
    expect(formatDateTime("2026-12-06T06:02:00Z", "en")).toBe("6 Dec 13:02");
  });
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

describe("formatMonthYear", () => {
  it("shows the Bangkok month and Buddhist year in Thai", () => {
    expect(formatMonthYear("2026-08-01T03:00:00Z")).toBe("ส.ค. 2569");
  });
  it("honours the en locale", () => {
    expect(formatMonthYear("2026-08-01T03:00:00Z", "en")).toBe("Aug 2026");
  });
  it("uses the Bangkok month at the month boundary", () => {
    // 17:30Z on 31 Jul is 00:30 on 1 Aug in Bangkok.
    expect(formatMonthYear("2026-07-31T17:30:00Z", "en")).toBe("Aug 2026");
  });
});
