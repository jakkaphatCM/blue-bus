import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { Dashboard } from "../types";
import { RevenueCard } from "./revenue-card";

const render = (revenue: Dashboard["revenue"]) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <RevenueCard revenue={revenue} />
    </NextIntlClientProvider>,
  );

const textIn = (html: string, testId: string) =>
  (new RegExp(`data-testid="${testId}"[^>]*>(.*?)</`).exec(html)?.[1] ?? "").trim();

describe("RevenueCard", () => {
  it("shows the three periods in baht with two decimals", () => {
    const html = render({ today: "18450.00", last7Days: "126300.00", allTime: "1482950.00" });
    expect(textIn(html, "dashboard-revenue-today")).toBe("฿18,450.00");
    expect(textIn(html, "dashboard-revenue-last7")).toBe("฿126,300.00");
    expect(textIn(html, "dashboard-revenue-all")).toBe("฿1,482,950.00");
  });

  it("shows zero as ฿0.00", () => {
    const html = render({ today: "0.00", last7Days: "0.00", allTime: "0.00" });
    expect(textIn(html, "dashboard-revenue-today")).toBe("฿0.00");
  });

  it("names the periods and what the figures count", () => {
    const html = render({ today: "0.00", last7Days: "0.00", allTime: "0.00" });
    for (const label of [
      "รายได้",
      "ตามวันที่ชำระเงิน · ไม่รวมที่ยกเลิกหรือหมดอายุ",
      "วันนี้",
      "7 วันล่าสุด",
      "ทั้งหมด",
    ]) {
      expect(html).toContain(label);
    }
  });
});
