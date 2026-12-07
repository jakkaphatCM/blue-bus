import { describe, expect, it } from "vitest";
import {
  formatDateTime,
  formatDepartureTime,
  formatMonthYear,
  formatShortDate,
  formatTime,
  formatTripDate,
} from "./format-date";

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

describe("formatTripDate", () => {
  it("shows the Bangkok weekday, date and Buddhist year in Thai", () => {
    expect(formatTripDate("2026-12-07T01:00:00Z")).toBe("จ. 7 ธ.ค. 2569");
  });
  it("honours the en locale", () => {
    expect(formatTripDate("2026-12-07T01:00:00Z", "en")).toBe("Mon 7 Dec 2026");
  });
  it("uses the Bangkok day at midnight", () => {
    expect(formatTripDate("2026-12-07T18:30:00Z")).toBe("อ. 8 ธ.ค. 2569");
  });
});

describe("formatShortDate", () => {
  it("shows the Bangkok weekday and date without the year", () => {
    expect(formatShortDate("2026-12-08T05:00:00Z")).toBe("อ. 8 ธ.ค.");
  });
  it("honours the en locale", () => {
    expect(formatShortDate("2026-12-08T05:00:00Z", "en")).toBe("Tue 8 Dec");
  });
  it("uses the Bangkok day at midnight", () => {
    expect(formatShortDate("2026-12-07T18:30:00Z")).toBe("อ. 8 ธ.ค.");
  });
});

describe("formatTime", () => {
  it("shows the Bangkok time as HH:mm", () => {
    expect(formatTime("2026-12-07T01:00:00Z")).toBe("08:00");
    expect(formatTime("2026-12-07T17:05:00Z")).toBe("00:05");
  });
});
