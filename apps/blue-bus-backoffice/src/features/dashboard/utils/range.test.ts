import { describe, expect, it } from "vitest";
import { addDays, parseDashboardRange, presetRange } from "./range";

const TODAY = "2026-12-11";

describe("parseDashboardRange", () => {
  it("reads no params as today", () => {
    expect(parseDashboardRange({}, TODAY)).toEqual({
      range: { from: TODAY, to: TODAY },
      preset: "today",
    });
  });

  it("reads from=to=today as the today preset", () => {
    expect(parseDashboardRange({ from: TODAY, to: TODAY }, TODAY).preset).toBe("today");
  });

  it("reads today..today+6 as next7", () => {
    expect(parseDashboardRange({ from: TODAY, to: "2026-12-17" }, TODAY)).toEqual({
      range: { from: TODAY, to: "2026-12-17" },
      preset: "next7",
    });
  });

  it("reads any other valid range as custom", () => {
    expect(parseDashboardRange({ from: "2026-12-01", to: "2026-12-05" }, TODAY)).toEqual({
      range: { from: "2026-12-01", to: "2026-12-05" },
      preset: "custom",
    });
  });

  it("falls back to today when from > to", () => {
    expect(parseDashboardRange({ from: "2026-12-05", to: "2026-12-01" }, TODAY).preset).toBe(
      "today",
    );
  });

  it("falls back to today when only one side is given", () => {
    expect(parseDashboardRange({ from: "2026-12-05" }, TODAY).range).toEqual({
      from: TODAY,
      to: TODAY,
    });
    expect(parseDashboardRange({ to: "2026-12-05" }, TODAY).range).toEqual({
      from: TODAY,
      to: TODAY,
    });
  });

  it("falls back to today for an impossible date", () => {
    expect(parseDashboardRange({ from: "2026-02-30", to: "2026-03-02" }, TODAY).preset).toBe(
      "today",
    );
  });

  it("uses the first value of an array param", () => {
    expect(
      parseDashboardRange({ from: ["2026-12-01", "2026-12-09"], to: ["2026-12-05"] }, TODAY).range,
    ).toEqual({ from: "2026-12-01", to: "2026-12-05" });
  });
});

describe("presetRange and addDays", () => {
  it("builds today and next7", () => {
    expect(presetRange("today", TODAY)).toEqual({ from: TODAY, to: TODAY });
    expect(presetRange("next7", "2026-12-28")).toEqual({ from: "2026-12-28", to: "2027-01-03" });
  });

  it("adds days across month and year ends, and back", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
  });
});
