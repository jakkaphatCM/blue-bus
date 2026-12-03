import { describe, expect, it } from "vitest";
import {
  clockOffsetMs,
  countdownProgress,
  countdownTone,
  formatMmSs,
  remainingMs,
} from "./countdown";

const at = (iso: string) => Date.parse(iso);

describe("remainingMs", () => {
  it("is unaffected by a client clock that is 5 minutes fast", () => {
    const offset = clockOffsetMs("2026-12-02T15:00:00Z", at("2026-12-02T15:05:00Z"));
    expect(remainingMs("2026-12-02T15:10:00Z", offset, at("2026-12-02T15:05:18Z"))).toBe(582_000);
  });

  it("never returns a negative remaining time", () => {
    const offset = clockOffsetMs("2026-12-02T15:00:00Z", at("2026-12-02T15:00:00Z"));
    expect(remainingMs("2026-12-02T15:10:00Z", offset, at("2026-12-02T15:25:00Z"))).toBe(0);
  });
});

describe("formatMmSs", () => {
  it("formats minutes and seconds with leading zeros", () => {
    expect(formatMmSs(582_000)).toBe("09:42");
    expect(formatMmSs(600_000)).toBe("10:00");
    expect(formatMmSs(0)).toBe("00:00");
  });

  it("rounds a partial second up so 00:00 shows only once time is up", () => {
    expect(formatMmSs(581_001)).toBe("09:42");
    expect(formatMmSs(1)).toBe("00:01");
  });
});

describe("countdownTone", () => {
  it("is lastMinute under 60 seconds and expired at zero", () => {
    expect(countdownTone(60_000)).toBe("active");
    expect(countdownTone(59_999)).toBe("lastMinute");
    expect(countdownTone(1)).toBe("lastMinute");
    expect(countdownTone(0)).toBe("expired");
  });
});

describe("countdownProgress", () => {
  it("is the share of the hold left, assuming 10 minutes when the length is unknown", () => {
    expect(countdownProgress(300_000, 600_000)).toBe(0.5);
    expect(countdownProgress(300_000, undefined)).toBe(0.5);
    expect(countdownProgress(0, 600_000)).toBe(0);
  });

  it("stays between 0 and 1", () => {
    expect(countdownProgress(900_000, undefined)).toBe(1);
    expect(countdownProgress(700_000, 600_000)).toBe(1);
    expect(countdownProgress(60_000, 0)).toBe(0.1);
  });
});
