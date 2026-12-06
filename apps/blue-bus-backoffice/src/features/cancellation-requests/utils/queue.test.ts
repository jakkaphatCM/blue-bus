import { describe, expect, it } from "vitest";
import { decidedBy, departureUrgency, historyBadge, rejectNoteSchema } from "./queue";

const NOW = "2026-12-06T10:00:00Z";
const at = (ms: number) => new Date(Date.parse(NOW) + ms).toISOString();
const MIN = 60_000;
const HOUR = 60 * MIN;

describe("departureUrgency", () => {
  it("is soon in hours at 23h59", () => {
    expect(departureUrgency(at(24 * HOUR - MIN), NOW)).toEqual({
      soon: true,
      label: { unit: "hours", value: 23 },
    });
  });

  it("is not soon at exactly 24h and counts days", () => {
    expect(departureUrgency(at(24 * HOUR), NOW)).toEqual({
      soon: false,
      label: { unit: "days", value: 1 },
    });
    expect(departureUrgency(at(5 * 24 * HOUR + 3 * HOUR), NOW).label).toEqual({
      unit: "days",
      value: 5,
    });
  });

  it("never goes negative", () => {
    expect(departureUrgency(at(-HOUR), NOW).label).toEqual({ unit: "hours", value: 0 });
  });
});

describe("departureUrgency without a server time", () => {
  it("falls back instead of returning NaN", () => {
    const fallback = { soon: false, label: { unit: "days", value: 0 } };
    expect(departureUrgency(at(HOUR), undefined)).toEqual(fallback);
    expect(departureUrgency(at(HOUR), null)).toEqual(fallback);
    expect(departureUrgency(at(HOUR), "")).toEqual(fallback);
  });
});

describe("historyBadge", () => {
  it("is first with no earlier requests", () => {
    expect(historyBadge(0)).toBe("first");
  });
  it("carries the count otherwise", () => {
    expect(historyBadge(3)).toEqual({ count: 3 });
  });
});

describe("decidedBy", () => {
  it("names the customer for a withdrawn request", () => {
    expect(decidedBy("withdrawn", null)).toEqual({ kind: "customer" });
  });
  it("is nobody for a lapsed request", () => {
    expect(decidedBy("lapsed", null)).toBeNull();
  });
  it("names the admin for approved and rejected", () => {
    expect(decidedBy("approved", "Somsri")).toEqual({ kind: "admin", name: "Somsri" });
    expect(decidedBy("rejected", null)).toBeNull();
  });
});

describe("rejectNoteSchema", () => {
  it("rejects blank", () => {
    const r = rejectNoteSchema.safeParse("   ");
    expect(r.success).toBe(false);
    expect(r.error?.issues[0]?.message).toBe("REQUIRED");
  });
  it("accepts 500 and rejects 501", () => {
    expect(rejectNoteSchema.safeParse("ก".repeat(500)).success).toBe(true);
    const r = rejectNoteSchema.safeParse("ก".repeat(501));
    expect(r.error?.issues[0]?.message).toBe("TOO_LONG");
  });
  it("trims", () => {
    expect(rejectNoteSchema.parse("  ok  ")).toBe("ok");
  });
});
