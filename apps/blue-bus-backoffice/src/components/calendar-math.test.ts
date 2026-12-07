import { describe, expect, it } from "vitest";
import {
  addDays,
  addMonths,
  monthGrid,
  parseDay,
  sameMonth,
  weekdayMonFirst,
} from "./calendar-math";

describe("calendar-math", () => {
  it("parses only YYYY-MM-DD", () => {
    expect(parseDay("2026-12-07")?.toISOString()).toBe("2026-12-07T00:00:00.000Z");
    expect(parseDay("7/12/2026")).toBeNull();
  });
  it("moves by days across months and years", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
  });
  it("moves by months, clamping the day of month", () => {
    expect(addMonths("2026-01-31", 1)).toBe("2026-02-28");
    expect(addMonths("2028-01-31", 1)).toBe("2028-02-29");
    expect(addMonths("2026-12-15", 1)).toBe("2027-01-15");
    expect(addMonths("2026-03-31", -12)).toBe("2025-03-31");
  });
  it("numbers weekdays from Monday", () => {
    expect(weekdayMonFirst("2026-12-07")).toBe(0); // Monday
    expect(weekdayMonFirst("2026-12-06")).toBe(6); // Sunday
  });
  it("lays a month out as 6 Monday-first weeks", () => {
    const grid = monthGrid("2026-12-20");
    expect(grid).toHaveLength(42);
    // 1 Dec 2026 is a Tuesday: the grid starts on Monday 30 Nov.
    expect(grid[0]).toBe("2026-11-30");
    expect(grid[1]).toBe("2026-12-01");
    expect(grid[41]).toBe("2027-01-10");
    expect(grid.every((d) => weekdayMonFirst(d) === grid.indexOf(d) % 7)).toBe(true);
  });
  it("starts on the 1st when the month starts on a Monday", () => {
    expect(monthGrid("2027-02-10")[0]).toBe("2027-02-01");
  });
  it("compares months", () => {
    expect(sameMonth("2026-12-01", "2026-12-31")).toBe(true);
    expect(sameMonth("2026-12-01", "2027-12-01")).toBe(false);
  });
});
