import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import { DASHBOARD_STATUSES, type RangedSummary, type DateRange, type RangePreset } from "../types";
import { bookingListLink } from "../utils/links";
import { BookingsCard } from "./bookings-card";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));

const TODAY = "2026-12-11";
const NEXT7: DateRange = { from: "2026-12-11", to: "2026-12-17" };

const summary: RangedSummary = {
  range: NEXT7,
  total: 142,
  byStatus: { pending_payment: 3, confirmed: 96, travelled: 18, cancelled: 11, expired: 14 },
  serverTime: "2026-12-11T07:32:00Z",
};

const render = (range: DateRange, preset: RangePreset, data: RangedSummary | undefined) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <BookingsCard summary={data} range={range} preset={preset} today={TODAY} />
    </NextIntlClientProvider>,
  );

const textOf = (html: string) =>
  html
    .replace(/<[^>]*>/g, " ")
    .replace(/&amp;/g, "&")
    .replace(/\s+/g, " ")
    .trim();

const openingTag = (html: string, testId: string) =>
  new RegExp(`<[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";

const hrefAttr = (href: string) => `href="${href.replaceAll("&", "&amp;")}"`;

describe("BookingsCard", () => {
  it("makes every count a link to the booking list for that status and range", () => {
    const html = render(NEXT7, "next7", summary);
    const total = openingTag(html, "dashboard-count-total");
    expect(total).toMatch(/^<a /);
    expect(total).toContain(hrefAttr(bookingListLink(NEXT7)));
    for (const status of DASHBOARD_STATUSES) {
      const tag = openingTag(html, `dashboard-count-${status}`);
      expect(tag, status).toMatch(/^<a /);
      expect(tag, status).toContain(hrefAttr(bookingListLink(NEXT7, status)));
    }
  });

  it("shows the total, each status with its label and count, and the list link", () => {
    const text = textOf(render(NEXT7, "next7", summary));
    expect(text).toContain("ทั้งหมด");
    expect(text).toContain("142");
    expect(text).toContain("ดูรายการ ›");
    for (const [label, count] of [
      ["รอชำระเงิน", 3],
      ["ยืนยันแล้ว", 96],
      ["เดินทางแล้ว", 18],
      ["ยกเลิกแล้ว", 11],
      ["หมดอายุ", 14],
    ] as const) {
      expect(text).toContain(`${label} ${String(count)}`);
    }
  });

  it("prints the travel dates the counts cover", () => {
    expect(textOf(render(NEXT7, "next7", summary))).toContain("วันเดินทาง 11–17 ธ.ค. 2569");
    expect(
      textOf(
        render({ from: TODAY, to: TODAY }, "today", {
          ...summary,
          range: { from: TODAY, to: TODAY },
        }),
      ),
    ).toContain("วันเดินทาง 11 ธ.ค. 2569");
  });

  it("marks only the active preset as pressed", () => {
    const html = render(NEXT7, "next7", summary);
    expect(openingTag(html, "dashboard-range-next7")).toContain('aria-pressed="true"');
    expect(openingTag(html, "dashboard-range-today")).toContain('aria-pressed="false"');
    expect(openingTag(html, "dashboard-range-custom")).toContain('aria-pressed="false"');
    expect(textOf(html)).toContain("วันนี้");
    expect(textOf(html)).toContain("7 วันข้างหน้า");
    expect(textOf(html)).toContain("กำหนดเอง");
  });

  it("opens the two date pickers for a custom range", () => {
    const html = render({ from: "2026-12-01", to: "2026-12-05" }, "custom", summary);
    expect(openingTag(html, "dashboard-range-custom")).toContain('aria-pressed="true"');
    expect(html).toContain('data-testid="dashboard-range-from"');
    expect(html).toContain('data-testid="dashboard-range-to"');
    expect(openingTag(render(NEXT7, "next7", summary), "dashboard-range-from")).toBe("");
  });

  it("keeps the header and range control while the counts load, with no count links", () => {
    const html = render(NEXT7, "next7", undefined);
    expect(textOf(html)).toContain("การจองตามวันเดินทาง");
    expect(html).toContain('data-testid="dashboard-range-next7"');
    expect(html).not.toContain('data-testid="dashboard-count-total"');
  });

  it("links and dates from the range the counts belong to, not the current one", () => {
    const other: DateRange = { from: "2026-12-01", to: "2026-12-05" };
    const html = render(other, "custom", summary);
    expect(openingTag(html, "dashboard-count-total")).toContain(hrefAttr(bookingListLink(NEXT7)));
    expect(openingTag(html, "dashboard-count-confirmed")).toContain(
      hrefAttr(bookingListLink(NEXT7, "confirmed")),
    );
    expect(textOf(html)).toContain("วันเดินทาง 11–17 ธ.ค. 2569");
  });

  it("shows the range line on mobile only while the counts are missing", () => {
    expect(render(NEXT7, "next7", summary)).toMatch(/max-lg:hidden">วันเดินทาง/);
    expect(render(NEXT7, "next7", undefined)).not.toMatch(/max-lg:hidden">วันเดินทาง/);
  });
});
