import { describe, expect, it } from "vitest";
import type { SyncReport } from "../types";
import { tEn, tTh } from "./test-translate";
import {
  arrivalOf,
  syncSummary,
  timelineSegments,
  toDuration,
  tripsPerWeek,
  weekdaysLabel,
  weekdaysPattern,
} from "./timetable";

describe("toDuration", () => {
  it("measures a same-day run", () => {
    expect(toDuration("08:00", "10:30")).toEqual({ minutes: 150, nextDay: false });
  });
  it("wraps past midnight", () => {
    expect(toDuration("21:00", "06:30")).toEqual({ minutes: 570, nextDay: true });
  });
  it("is null when equal", () => {
    expect(toDuration("08:00", "08:00")).toBeNull();
  });
  it("is null for a malformed time", () => {
    expect(toDuration("8", "10:00")).toBeNull();
  });
});

describe("arrivalOf", () => {
  it("adds minutes", () => {
    expect(arrivalOf("08:00", 150)).toEqual({ time: "10:30", nextDay: false });
  });
  it("flags the next day", () => {
    expect(arrivalOf("21:00", 570)).toEqual({ time: "06:30", nextDay: true });
  });
});

describe("weekdaysPattern", () => {
  it("classifies the days", () => {
    expect(weekdaysPattern([1, 2, 3, 4, 5, 6, 7]).kind).toBe("all");
    expect(weekdaysPattern([5, 4, 3, 2, 1]).kind).toBe("weekdays");
    expect(weekdaysPattern([7, 1, 4])).toEqual({ kind: "days", days: [1, 4, 7] });
  });
});

describe("weekdaysLabel", () => {
  it("says every day", () => {
    expect(weekdaysLabel([1, 2, 3, 4, 5, 6, 7], tTh)).toBe("ทุกวัน");
    expect(weekdaysLabel([1, 2, 3, 4, 5, 6, 7], tEn)).toBe("Every day");
  });
  it("says Monday to Friday", () => {
    expect(weekdaysLabel([5, 4, 3, 2, 1], tTh)).toBe("จ.–ศ.");
    expect(weekdaysLabel([5, 4, 3, 2, 1], tEn)).toBe("Mon–Fri");
  });
  it("joins the rest in week order", () => {
    expect(weekdaysLabel([7, 1, 4], tTh)).toBe("จ. พฤ. อา.");
    expect(weekdaysLabel([7, 1, 4], tEn)).toBe("Mon Thu Sun");
  });
});

describe("tripsPerWeek", () => {
  it("counts distinct days", () => {
    expect(tripsPerWeek([1, 1, 3])).toBe(2);
  });
});

describe("timelineSegments", () => {
  it("keeps a same-day run on its day", () => {
    expect(timelineSegments("08:00", 150, [2])).toEqual([
      { day: 2, start: 480, end: 630, spill: false },
    ]);
  });
  it("splits an overnight run into the next day", () => {
    expect(timelineSegments("21:00", 570, [3])).toEqual([
      { day: 3, start: 1260, end: 1440, spill: false },
      { day: 4, start: 0, end: 390, spill: true },
    ]);
  });
  it("spills Sunday into Monday", () => {
    expect(timelineSegments("21:00", 570, [7])).toEqual([
      { day: 7, start: 1260, end: 1440, spill: false },
      { day: 1, start: 0, end: 390, spill: true },
    ]);
  });
});

describe("syncSummary", () => {
  const empty: SyncReport = {
    created: 0,
    removed: 0,
    repriced: 0,
    kept: [],
    skipped: [],
    unassigned: [],
  };
  it("has no attention when nothing needs a look", () => {
    expect(syncSummary({ ...empty, created: 3 })).toMatchObject({ created: 3, attention: false });
  });
  it("flags skipped days", () => {
    const s = syncSummary({
      ...empty,
      removed: 2,
      repriced: 1,
      skipped: [{ date: "2026-12-12", reason: "bus_busy" }],
    });
    expect(s).toMatchObject({ removed: 2, repriced: 1, skippedCount: 1, attention: true });
  });
});
