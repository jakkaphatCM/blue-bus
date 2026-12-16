import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { RouteDetail } from "../types";
import { ConfirmRouteDialog } from "./confirm-route-dialog";
import { RouteInfoCard } from "./route-info-card";
import { RouteStatusPanel, type RouteDialog } from "./route-status-card";

// No DOM environment in this app: the cards are rendered to static markup.
// The panel gets the open dialog as a prop, so "opens a confirm" is read as
// "the button is enabled and asks for that dialog" plus the dialog itself.

const route: RouteDetail = {
  id: "r1",
  origin: {
    id: "s1",
    nameTh: "หมอชิต 2",
    nameEn: "Mo Chit 2",
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "999 ถนนกำแพงเพชร 2",
  },
  destination: {
    id: "s2",
    nameTh: "อาเขต",
    nameEn: "Arcade",
    province: "เชียงใหม่",
    provinceEn: null,
    address: "ถนนมหิดล ตำบลช้างคลาน",
  },
  status: "active",
  usable: true,
  reverse: { id: "r2", status: "active" },
  stationsEditable: true,
  deactivate: { allowed: true, reason: null, activeSchedules: [], upcomingTrips: [] },
  delete: { allowed: true, reason: null, tripCount: 0, scheduleCount: 0 },
};

const blocked: RouteDetail = {
  ...route,
  stationsEditable: false,
  deactivate: {
    allowed: false,
    reason: "has_active_schedules",
    activeSchedules: [
      { id: "sc1", departureTime: "08:00", weekdays: [1, 2, 3, 4, 5, 6, 7], busPlate: "11-1101" },
      { id: "sc2", departureTime: "13:30", weekdays: [1, 2, 3, 4, 5], busPlate: "10-1004" },
    ],
    upcomingTrips: [
      { id: "t1", departureAt: "2026-12-14T01:00:00Z", booked: 12 },
      { id: "t2", departureAt: "2026-12-14T06:30:00Z", booked: 0 },
      { id: "t3", departureAt: "2026-12-15T01:00:00Z", booked: 1 },
    ],
  },
  delete: { allowed: false, reason: "has_trips", tripCount: 42, scheduleCount: 3 },
};

function wrap(node: React.ReactNode): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        {node}
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

function renderPanel(r: RouteDetail, onOpen: (d: RouteDialog) => void = () => undefined) {
  return wrap(<RouteStatusPanel route={r} onOpen={onOpen} />);
}

/** The text a reader gets: tags dropped, so the arrow icon's sr-only "→" stays. */
function text(html: string): string {
  return html.replace(/<[^>]+>/g, "");
}

function button(html: string, testId: string): string {
  return new RegExp(`<button[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}

describe("RouteStatusPanel", () => {
  it("offers deactivate and delete when nothing blocks them", () => {
    const html = renderPanel(route);
    expect(button(html, "route-deactivate")).not.toContain('disabled=""');
    expect(button(html, "route-delete")).not.toContain('disabled=""');
    expect(html).not.toContain("ปิดใช้งานไม่ได้");
  });

  it("lists each active slot as time · weekdays · plate, with a link to the origin province's timetable", () => {
    const html = renderPanel(blocked);
    expect(html).toContain("ปิดใช้งานไม่ได้ จัดการรายการเหล่านี้ก่อน:");
    expect(html).toContain("ตารางเดินรถที่เปิดอยู่ (2)");
    expect(html).toContain("08:00 · ทุกวัน · 11-1101");
    expect(html).toContain("13:30 · จ.–ศ. · 10-1004");
    expect(html).toContain(
      `href="/admin/schedules?province=${encodeURIComponent("กรุงเทพมหานคร")}"`,
    );
    expect(html).toMatch(/<a[^>]*href="\/admin\/schedules\?province=[^"]*"[^>]*>ไปหน้าตารางเดินรถ/);
    expect(button(html, "route-deactivate")).toContain('disabled=""');
  });

  it("lists every upcoming trip with its bookings, each linking to the trip", () => {
    const html = renderPanel(blocked);
    expect(html).toContain("เที่ยวรถที่จะออกและยังไม่ยกเลิก (3)");
    expect(html).toMatch(
      /<a[^>]*href="\/admin\/trips\/t1"[^>]*>[\s\S]*?14 ธ.ค. 08:00[\s\S]*?มีผู้จอง 12/,
    );
    expect(html).toMatch(
      /<a[^>]*href="\/admin\/trips\/t2"[^>]*>[\s\S]*?14 ธ.ค. 13:30[\s\S]*?ไม่มีผู้จอง/,
    );
    expect(html).toMatch(
      /<a[^>]*href="\/admin\/trips\/t3"[^>]*>[\s\S]*?15 ธ.ค. 08:00[\s\S]*?มีผู้จอง 1/,
    );
  });

  it("shows the first 5 upcoming trips and a button to show all of them", () => {
    const trips = Array.from({ length: 7 }, (_, i) => ({
      id: `t${String(i + 1)}`,
      departureAt: `2026-12-${String(14 + i)}T01:00:00Z`,
      booked: 0,
    }));
    const html = renderPanel({
      ...blocked,
      deactivate: { ...blocked.deactivate, upcomingTrips: trips },
    });
    expect(html).toContain("เที่ยวรถที่จะออกและยังไม่ยกเลิก (7)");
    expect(html).toContain('href="/admin/trips/t5"');
    expect(html).not.toContain('href="/admin/trips/t6"');
    expect(html).toMatch(/<button[^>]*aria-expanded="false"[^>]*>แสดงทั้งหมด \(7\)<\/button>/);
  });

  it("lists 5 or fewer upcoming trips without a button", () => {
    expect(renderPanel(blocked)).not.toContain("แสดงทั้งหมด");
  });

  it("says why the route cannot be deleted, with the count", () => {
    const html = renderPanel(blocked);
    expect(html).toContain("ลบไม่ได้: เส้นทางนี้มีเที่ยวรถแล้ว 42 เที่ยว");
    expect(button(html, "route-delete")).toContain('disabled=""');
  });

  it("counts the slots when they are what blocks the delete", () => {
    const html = renderPanel({
      ...route,
      delete: { allowed: false, reason: "has_schedules", tripCount: 0, scheduleCount: 2 },
    });
    expect(html).toContain("ลบไม่ได้: เส้นทางนี้มีตารางเดินรถ 2 รายการ");
  });

  it("offers activate on an inactive route", () => {
    const html = renderPanel({ ...route, status: "inactive" });
    expect(button(html, "route-activate")).not.toContain('disabled=""');
    expect(html).not.toContain('data-testid="route-deactivate"');
  });
});

describe("RouteInfoCard", () => {
  it("shows both stations with their addresses, linking to the stations", () => {
    const html = wrap(<RouteInfoCard route={route} />);
    expect(html).toMatch(/<a[^>]*href="\/admin\/stations\/s1"[^>]*>กรุงเทพมหานคร \(หมอชิต 2\)/);
    expect(html).toContain("999 ถนนกำแพงเพชร 2");
    expect(html).toMatch(/<a[^>]*href="\/admin\/stations\/s2"[^>]*>เชียงใหม่ \(อาเขต\)/);
    expect(html).toContain("ถนนมหิดล ตำบลช้างคลาน");
  });

  it("links to the return route with both provinces, drawing the arrow as an icon", () => {
    const html = wrap(<RouteInfoCard route={route} />);
    const link = /<a[^>]*href="\/admin\/routes\/r2"[^>]*>[\s\S]*?<\/a>/.exec(html)?.[0] ?? "";
    expect(text(link)).toBe("เชียงใหม่ (อาเขต) → กรุงเทพมหานคร (หมอชิต 2)");
    expect(link).toContain('data-testid="route-arrow"');
  });

  it("says ไม่มี when there is no return route", () => {
    const html = wrap(<RouteInfoCard route={{ ...route, reverse: null }} />);
    expect(html).toContain('data-testid="route-no-reverse"');
    expect(html).not.toContain("/admin/routes/r2");
  });

  it("offers to edit the stations while the route has no history", () => {
    const html = wrap(<RouteInfoCard route={route} />);
    expect(button(html, "route-edit-stations")).not.toBe("");
  });

  it("explains instead of offering the edit once the route has trips", () => {
    const html = wrap(<RouteInfoCard route={blocked} />);
    expect(html).not.toContain('data-testid="route-edit-stations"');
    expect(html).toContain(
      "เปลี่ยนต้นทางหรือปลายทางไม่ได้ เพราะเส้นทางนี้มีเที่ยวรถแล้ว ถ้าต้องการเส้นทางใหม่ ให้เพิ่มเส้นทางใหม่แล้วปิดเส้นทางนี้",
    );
  });
});

describe("ConfirmRouteDialog", () => {
  it("asks to confirm the delete, naming both stations", () => {
    const html = wrap(
      <ConfirmRouteDialog
        action="delete"
        route={route}
        onConfirm={() => Promise.resolve()}
        onClose={() => undefined}
      />,
    );
    expect(html).toContain('data-testid="route-delete-dialog"');
    expect(text(html)).toContain("ลบเส้นทาง กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต) ไหม");
    expect(html).toContain('data-testid="route-arrow"');
  });
});
