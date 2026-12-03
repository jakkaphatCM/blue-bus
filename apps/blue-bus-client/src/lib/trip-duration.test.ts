import { describe, expect, it } from "vitest";
import { tripDuration } from "./trip-duration";

describe("tripDuration", () => {
  it("spans midnight", () => {
    expect(tripDuration("2026-12-02T13:00:00Z", "2026-12-02T23:00:00Z")).toEqual({
      hours: 10,
      minutes: 0,
    });
  });
  it("keeps leftover minutes", () => {
    expect(tripDuration("2026-12-02T01:15:00Z", "2026-12-02T10:45:00Z")).toEqual({
      hours: 9,
      minutes: 30,
    });
  });
});
