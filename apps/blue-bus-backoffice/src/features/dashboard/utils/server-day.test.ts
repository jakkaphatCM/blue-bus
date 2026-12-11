import { describe, expect, it } from "vitest";
import { oldestServerTime, rolledOverDay } from "./server-day";

describe("oldestServerTime", () => {
  it("picks the older instant, or the one present", () => {
    expect(oldestServerTime("2026-12-11T07:00:00Z", "2026-12-11T07:05:00Z")).toBe(
      "2026-12-11T07:00:00Z",
    );
    expect(oldestServerTime("2026-12-11T07:05:00Z", "2026-12-11T07:00:00Z")).toBe(
      "2026-12-11T07:00:00Z",
    );
    expect(oldestServerTime(undefined, "x")).toBe("x");
    expect(oldestServerTime("x", undefined)).toBe("x");
    expect(oldestServerTime(undefined, undefined)).toBeUndefined();
  });
});

describe("rolledOverDay", () => {
  it("is null on the same Bangkok day", () => {
    expect(rolledOverDay("2026-12-11", ["2026-12-11T16:59:00Z"])).toBeNull();
  });

  it("returns the new day after Bangkok midnight (17:00 UTC)", () => {
    expect(rolledOverDay("2026-12-11", ["2026-12-11T17:00:00Z"])).toBe("2026-12-12");
  });

  it("uses the latest of the two times and ignores missing ones", () => {
    expect(rolledOverDay("2026-12-11", ["2026-12-11T10:00:00Z", "2026-12-11T18:00:00Z"])).toBe(
      "2026-12-12",
    );
    expect(rolledOverDay("2026-12-11", [undefined, undefined])).toBeNull();
  });
});
