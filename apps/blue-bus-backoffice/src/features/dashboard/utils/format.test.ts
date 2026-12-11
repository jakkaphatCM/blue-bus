import { describe, expect, it } from "vitest";
import { bangkokDay, formatRangeDays, formatWeekdayDay } from "./format";

describe("formatRangeDays", () => {
  it("prints one day, a range in one month, across months and across years in Thai", () => {
    expect(formatRangeDays({ from: "2026-12-11", to: "2026-12-11" }, "th")).toBe("11 ธ.ค. 2569");
    expect(formatRangeDays({ from: "2026-12-11", to: "2026-12-17" }, "th")).toBe("11–17 ธ.ค. 2569");
    expect(formatRangeDays({ from: "2026-11-28", to: "2026-12-04" }, "th")).toBe(
      "28 พ.ย. – 4 ธ.ค. 2569",
    );
    expect(formatRangeDays({ from: "2026-12-28", to: "2027-01-03" }, "th")).toBe(
      "28 ธ.ค. 2569 – 3 ม.ค. 2570",
    );
  });

  it("uses the Gregorian year in English", () => {
    expect(formatRangeDays({ from: "2026-12-11", to: "2026-12-17" }, "en")).toBe("11–17 Dec 2026");
  });
});

describe("formatWeekdayDay", () => {
  it("spells the weekday out with the day and month", () => {
    expect(formatWeekdayDay("2026-12-12", "th")).toBe("เสาร์ 12 ธ.ค.");
    expect(formatWeekdayDay("2026-12-12", "en")).toBe("Saturday 12 Dec");
  });
});

describe("bangkokDay", () => {
  it("reads the calendar day in Asia/Bangkok, not UTC", () => {
    expect(bangkokDay("2026-12-11T16:59:59Z")).toBe("2026-12-11");
    expect(bangkokDay("2026-12-11T17:00:00Z")).toBe("2026-12-12");
  });
});
