import { describe, expect, it } from "vitest";
import { busesParams, isProbeComplete } from "./trips-api";

describe("isProbeComplete", () => {
  it("needs a time, a duration and a weekday for a slot", () => {
    const ok = { departureTime: "08:00", durationMinutes: 150, weekdays: [1] };
    expect(isProbeComplete(ok)).toBe(true);
    expect(isProbeComplete({ ...ok, departureTime: "" })).toBe(false);
    expect(isProbeComplete({ ...ok, durationMinutes: 0 })).toBe(false);
    expect(isProbeComplete({ ...ok, durationMinutes: 1440 })).toBe(false);
    expect(isProbeComplete({ ...ok, weekdays: [] })).toBe(false);
  });
  it("needs arrival after departure for a trip", () => {
    const dep = "2026-12-12T01:00:00Z";
    expect(isProbeComplete({ departureAt: dep, arrivalAt: "2026-12-12T03:00:00Z" })).toBe(true);
    expect(isProbeComplete({ departureAt: dep, arrivalAt: dep })).toBe(false);
    expect(isProbeComplete({ departureAt: "", arrivalAt: dep })).toBe(false);
  });
});

describe("busesParams", () => {
  it("is empty without a probe", () => {
    expect(busesParams()).toEqual({});
  });
  it("sends weekdays comma-separated and sorted", () => {
    expect(
      busesParams({
        departureTime: "08:00",
        durationMinutes: 150,
        weekdays: [3, 1],
        excludeScheduleId: "s1",
      }),
    ).toEqual({
      departureTime: "08:00",
      durationMinutes: 150,
      weekdays: "1,3",
      excludeScheduleId: "s1",
    });
  });
  it("sends the trip range", () => {
    expect(busesParams({ departureAt: "a", arrivalAt: "b" })).toEqual({
      departureAt: "a",
      arrivalAt: "b",
    });
  });
  it("sends the trip being edited so it never clashes with itself", () => {
    expect(busesParams({ departureAt: "a", arrivalAt: "b", excludeTripId: "t1" })).toEqual({
      departureAt: "a",
      arrivalAt: "b",
      excludeTripId: "t1",
    });
  });
});
