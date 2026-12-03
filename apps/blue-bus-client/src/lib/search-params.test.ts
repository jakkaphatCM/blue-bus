import { describe, expect, it } from "vitest";
import { prefillDate } from "./search-params";

describe("prefillDate", () => {
  it("keeps today and later days", () => {
    expect(prefillDate("2026-12-03", "2026-12-03")).toBe("2026-12-03");
    expect(prefillDate("2026-12-05", "2026-12-03")).toBe("2026-12-05");
  });

  it("drops past, invalid and missing dates", () => {
    expect(prefillDate("2020-01-01", "2026-12-03")).toBeUndefined();
    expect(prefillDate("2026-13-45", "2026-12-03")).toBeUndefined();
    expect(prefillDate("soon", "2026-12-03")).toBeUndefined();
    expect(prefillDate(undefined, "2026-12-03")).toBeUndefined();
  });
});
