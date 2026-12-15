import { describe, expect, it } from "vitest";
import {
  addDays,
  bangkokDateKey,
  bangkokHour,
  dayOffset,
  durationMinutes,
  formatClock,
  formatClockSeconds,
  formatDate,
  formatDateTile,
  formatTripDate,
  formatTripDay,
  formatWeekday,
  isDateKey,
} from "./bangkok-time";

describe("bangkok-time", () => {
  describe("formatDateTile", () => {
    it("splits a Bangkok departure into weekday, day and month with a short Buddhist year", () => {
      expect(formatDateTile("2026-12-06T13:00:00Z", "th")).toEqual({
        weekday: "อา.",
        day: "6",
        monthYear: "ธ.ค. 69",
        year: 2026,
      });
    });

    it("writes the short Gregorian year with an apostrophe in en, so it is not read as a day", () => {
      expect(formatDateTile("2026-12-06T13:00:00Z", "en")).toEqual({
        weekday: "Sun",
        day: "6",
        monthYear: "Dec ’26",
        year: 2026,
      });
    });

    it("uses the Bangkok calendar day across midnight and the new year", () => {
      expect(formatDateTile("2026-12-31T18:00:00Z", "th")).toEqual({
        weekday: "ศ.",
        day: "1",
        monthYear: "ม.ค. 70",
        year: 2027,
      });
    });
  });

  it("formats a Bangkok trip date in Thai with the Buddhist year", () => {
    expect(formatTripDate("2026-12-02T13:00:00Z", "th")).toBe("พ. 2 ธ.ค. 2569");
  });

  it("formats a plain date key without shifting the day", () => {
    expect(formatTripDate("2026-12-02", "th")).toBe("พ. 2 ธ.ค. 2569");
  });

  it("formats a trip day without the year", () => {
    expect(formatTripDay("2026-12-12T23:00:00Z", "th")).toBe("อา. 13 ธ.ค.");
    expect(formatTripDay("2026-12-12T23:00:00Z", "en")).toBe("Sun, 13 Dec");
  });

  it("formats a trip date in English", () => {
    expect(formatTripDate("2026-12-02T13:00:00Z", "en")).toBe("Wed, 2 Dec 2026");
  });

  it("accepts only real calendar days as date keys", () => {
    expect(isDateKey("2026-12-03")).toBe(true);
    expect(isDateKey("2028-02-29")).toBe(true);
    expect(isDateKey("2026-13-45")).toBe(false);
    expect(isDateKey("2026-02-30")).toBe(false);
    expect(isDateKey("2026-12-3")).toBe(false);
    expect(isDateKey("")).toBe(false);
  });

  it("formats a date key without the weekday", () => {
    expect(formatDate("2026-12-02", "th")).toBe("2 ธ.ค. 2569");
    expect(formatDate("2026-12-02", "en")).toBe("2 Dec 2026");
  });

  it("names the weekday of a date key", () => {
    expect(formatWeekday("2026-12-02", "th")).toBe("วันพุธ");
    expect(formatWeekday("2026-12-02", "en")).toBe("Wednesday");
  });

  it("formats the clock in Bangkok time", () => {
    expect(formatClock("2026-12-02T13:00:00Z", "th")).toBe("20:00");
  });

  it("formats the clock with seconds", () => {
    expect(formatClockSeconds(new Date("2026-12-02T07:52:10Z"), "th")).toBe("14:52:10");
  });

  it("counts a next-day arrival as one day later in Bangkok", () => {
    expect(dayOffset("2026-12-02T13:00:00Z", "2026-12-02T23:00:00Z")).toBe(1);
  });

  it("counts a same-day arrival as zero days later", () => {
    expect(dayOffset("2026-12-02T01:00:00Z", "2026-12-02T05:00:00Z")).toBe(0);
  });

  it("uses the Bangkok date near midnight UTC", () => {
    expect(bangkokDateKey(new Date("2026-12-02T18:30:00Z"))).toBe("2026-12-03");
  });

  it("adds days across a month and year boundary", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
  });

  it("measures the trip duration in minutes", () => {
    expect(durationMinutes("2026-12-02T13:00:00Z", "2026-12-02T23:00:00Z")).toBe(600);
  });
});

describe("bangkokHour", () => {
  it("reads the Bangkok hour whatever the offset", () => {
    expect(bangkokHour("2026-12-15T22:30:00Z")).toBe(5);
    expect(bangkokHour("2026-12-16T00:05:00+07:00")).toBe(0);
    expect(bangkokHour("2026-12-16T23:59:00+07:00")).toBe(23);
  });
});
