import { describe, expect, it } from "vitest";
import { formatLongDate, formatMonthYear } from "@/lib/bangkok-time";
import { addMonths, dayOfWeek, isBeforeToday, monthGrid, monthOf, shiftMonth } from "./calendar";

describe("calendar", () => {
  it("lays out December 2026 from Sunday, with 1 Dec on a Tuesday", () => {
    const grid = monthGrid("2026-12");
    expect(grid).toHaveLength(5);
    expect(grid[0]).toEqual([
      null,
      null,
      "2026-12-01",
      "2026-12-02",
      "2026-12-03",
      "2026-12-04",
      "2026-12-05",
    ]);
    expect(grid[4]).toEqual([
      "2026-12-27",
      "2026-12-28",
      "2026-12-29",
      "2026-12-30",
      "2026-12-31",
      null,
      null,
    ]);
    expect(grid.every((week) => week.length === 7)).toBe(true);
  });

  it("includes 29 February in a leap year", () => {
    const days = monthGrid("2028-02")
      .flat()
      .filter((d) => d !== null);
    expect(days).toHaveLength(29);
    expect(days.at(-1)).toBe("2028-02-29");
    // 1 Feb 2028 is a Tuesday.
    expect(monthGrid("2028-02")[0]?.slice(0, 3)).toEqual([null, null, "2028-02-01"]);
  });

  it("moves months across a year boundary", () => {
    expect(addMonths("2026-12", 1)).toBe("2027-01");
    expect(addMonths("2027-01", -1)).toBe("2026-12");
    expect(addMonths("2026-12", 14)).toBe("2028-02");
  });

  it("keeps the day when shifting months, clamped to the month's end", () => {
    expect(shiftMonth("2027-01-31", 1)).toBe("2027-02-28");
    expect(shiftMonth("2026-12-15", -1)).toBe("2026-11-15");
  });

  it("reads the month and the weekday of a date key", () => {
    expect(monthOf("2026-12-03")).toBe("2026-12");
    expect(dayOfWeek("2026-12-03")).toBe(4);
  });

  it("formats the month header with the Buddhist year in Thai", () => {
    expect(formatMonthYear("2026-12", "th")).toBe("ธันวาคม 2569");
    expect(formatMonthYear("2026-12", "en")).toBe("December 2026");
  });

  it("labels a day with its weekday", () => {
    expect(formatLongDate("2026-12-03", "th")).toBe("พฤหัสบดี 3 ธันวาคม 2569");
    expect(formatLongDate("2026-12-03", "en")).toBe("Thursday 3 December 2026");
  });

  it("disables only the days before today", () => {
    expect(isBeforeToday("2026-12-02", "2026-12-03")).toBe(true);
    expect(isBeforeToday("2026-12-03", "2026-12-03")).toBe(false);
    expect(isBeforeToday("2027-01-01", "2026-12-03")).toBe(false);
  });
});
