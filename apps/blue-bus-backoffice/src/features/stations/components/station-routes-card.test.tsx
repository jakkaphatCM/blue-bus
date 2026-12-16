import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StationDetail, StationRoute } from "../types";
import { StationRoutesCard } from "./station-routes-card";

// No DOM environment in this app: the card is rendered to static markup, so
// only the collapsed state is read here (ShowAllToggle covers the expanded one).

const here = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2",
};

function routes(count: number): StationRoute[] {
  return Array.from({ length: count }, (_, i) => ({
    id: `r${String(i + 1)}`,
    origin: here,
    destination: {
      id: `s${String(i + 1)}`,
      nameTh: `บขส. ${String(i + 1)}`,
      nameEn: null,
      province: "เชียงใหม่",
      provinceEn: null,
      address: "a",
    },
    status: "active",
    usable: true,
  }));
}

function render(count: number): string {
  const station: StationDetail = {
    ...here,
    status: "active",
    activeRouteCount: count,
    routes: routes(count),
    deactivate: { allowed: true, reason: null, activeRouteCount: 0 },
    delete: { allowed: true, reason: null, routeCount: 0, homeStaff: [] },
  };
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <StationRoutesCard station={station} />
    </NextIntlClientProvider>,
  );
}

function rowCount(html: string): number {
  return html.match(/data-testid="station-route"/g)?.length ?? 0;
}

describe("StationRoutesCard", () => {
  it("shows the first 8 routes and a button to show all of them", () => {
    const html = render(10);
    expect(rowCount(html)).toBe(8);
    expect(html).toContain("เส้นทางที่ผ่านสถานีนี้ (10)");
    expect(html).toContain('href="/admin/routes/r8"');
    expect(html).not.toContain('href="/admin/routes/r9"');
    expect(html).toMatch(/<button[^>]*aria-expanded="false"[^>]*>แสดงทั้งหมด \(10\)<\/button>/);
  });

  it("draws each route's arrow as an icon and keeps the arrow text for screen readers", () => {
    const html = render(1);
    expect(html).toContain('data-testid="route-arrow"');
    expect(html.replace(/<[^>]+>/g, "")).toContain("หมอชิต 2 → เชียงใหม่ (บขส. 1)");
  });

  it("links to the route list searched for this station", () => {
    expect(render(2)).toMatch(
      new RegExp(
        `<a[^>]*href="/admin/routes\\?q=${encodeURIComponent("หมอชิต")}\\+2"[^>]*>ไปหน้าเส้นทาง`,
      ),
    );
  });

  it("lists every route without a button when there are 8 or fewer", () => {
    const html = render(8);
    expect(rowCount(html)).toBe(8);
    expect(html).not.toContain("แสดงทั้งหมด");
  });
});
