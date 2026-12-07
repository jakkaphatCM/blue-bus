import { describe, expect, it } from "vitest";
import type { ApiFieldError } from "@/lib/api-error";
import type { Schedule } from "../types";
import { conflictParams, formatServiceDate, groupGaps, slotCounts } from "./schedule-notes";

describe("formatServiceDate", () => {
  it("shows the weekday, day and month of a Bangkok date", () => {
    // 2026-12-11 is a Friday.
    expect(formatServiceDate("2026-12-11")).toBe("ศ. 11 ธ.ค.");
    expect(formatServiceDate("2026-12-11", "en")).toBe("Fri 11 Dec");
  });
});

describe("groupGaps", () => {
  it("groups dates by reason, in order of each reason's first date", () => {
    expect(
      groupGaps([
        { date: "2026-12-11", reason: "bus_busy" },
        { date: "2026-12-12", reason: "pending" },
        { date: "2026-12-13", reason: "bus_busy" },
      ]),
    ).toEqual([
      { reason: "bus_busy", dates: ["2026-12-11", "2026-12-13"] },
      { reason: "pending", dates: ["2026-12-12"] },
    ]);
  });
  it("is empty without gaps", () => {
    expect(groupGaps([])).toEqual([]);
  });
});

describe("conflictParams", () => {
  const station = { id: "s1", nameTh: "หมอชิต 2", nameEn: "Mo Chit 2", province: "กรุงเทพมหานคร" };
  const params = {
    scheduleId: "sch1",
    origin: station,
    destination: { ...station, id: "s2", nameEn: null },
    departureTime: "10:00",
    arrivalTime: "22:00",
    weekdays: [1, 2, 3, 4, 5, 6, 7],
  };
  it("reads a SCHEDULE_BUS_CONFLICT field's params", () => {
    const field: ApiFieldError = { field: "busId", code: "SCHEDULE_BUS_CONFLICT", params };
    expect(conflictParams(field)).toEqual(params);
  });
  it("refuses other codes and malformed params", () => {
    expect(conflictParams(undefined)).toBeNull();
    expect(conflictParams({ field: "busId", code: "REQUIRED" })).toBeNull();
    expect(
      conflictParams({
        field: "busId",
        code: "SCHEDULE_BUS_CONFLICT",
        params: { ...params, origin: "x" },
      }),
    ).toBeNull();
    expect(
      conflictParams({
        field: "busId",
        code: "SCHEDULE_BUS_CONFLICT",
        params: { ...params, weekdays: ["1"] },
      }),
    ).toBeNull();
  });
});

describe("slotCounts", () => {
  it("counts all and active slots", () => {
    const s = (active: boolean) => ({ active }) as Schedule;
    expect(slotCounts([s(true), s(false), s(true)])).toEqual({ total: 3, active: 2 });
  });
});
