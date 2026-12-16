import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StationDetail } from "../types";
import { ConfirmStationDialog } from "./confirm-station-dialog";
import { StationStatusPanel, type StationDialog } from "./station-status-card";

// No DOM environment in this app: the card is rendered to static markup.
// The panel gets the open dialog as a prop, so "opens a confirm" is read as
// "the button is enabled and asks for that dialog" plus the dialog itself.

const station: StationDetail = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2",
  status: "active",
  activeRouteCount: 0,
  routes: [],
  deactivate: { allowed: true, reason: null, activeRouteCount: 0 },
  delete: { allowed: true, reason: null, routeCount: 0, homeStaff: [] },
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

function renderPanel(s: StationDetail, onOpen: (d: StationDialog) => void = () => undefined) {
  return wrap(<StationStatusPanel station={s} onOpen={onOpen} />);
}

function button(html: string, testId: string): string {
  return new RegExp(`<button[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}

describe("StationStatusPanel", () => {
  it("explains a blocked deactivate with the count and disables the button", () => {
    const html = renderPanel({
      ...station,
      activeRouteCount: 6,
      deactivate: { allowed: false, reason: "has_active_routes", activeRouteCount: 6 },
    });
    expect(html).toContain("ปิดใช้งานไม่ได้: ยังมีเส้นทางที่เปิดใช้งานผ่านสถานีนี้ 6 เส้นทาง ปิดเส้นทางเหล่านั้นก่อน");
    expect(button(html, "station-deactivate")).toContain('disabled=""');
  });

  it("offers deactivate when nothing blocks it", () => {
    const html = renderPanel(station);
    expect(button(html, "station-deactivate")).not.toContain('disabled=""');
    expect(html).not.toContain("ปิดใช้งานไม่ได้");
  });

  it("offers activate on an inactive station", () => {
    const html = renderPanel({ ...station, status: "inactive" });
    expect(button(html, "station-activate")).not.toContain('disabled=""');
    expect(html).not.toContain('data-testid="station-deactivate"');
  });

  it("explains a delete blocked by routes with their count", () => {
    const html = renderPanel({
      ...station,
      delete: { allowed: false, reason: "has_routes", routeCount: 8, homeStaff: [] },
    });
    expect(html).toContain("สถานีนี้มี 8 เส้นทาง จึงลบไม่ได้ (ปิดใช้งานแทน)");
    expect(button(html, "station-delete")).toContain('disabled=""');
  });

  it("names the staff who have it as a home station, each linking to their page", () => {
    const html = renderPanel({
      ...station,
      delete: {
        allowed: false,
        reason: "home_station",
        routeCount: 0,
        homeStaff: [
          { id: "u1", name: "วิภา สุขใจ" },
          { id: "u2", name: "สมชาย ใจดี" },
        ],
      },
    });
    expect(html).toContain("สถานีนี้เป็นสถานีประจำของพนักงาน 2 คน");
    expect(html).toMatch(/<a[^>]*href="\/admin\/staff\/u1"[^>]*>วิภา สุขใจ<\/a>/);
    expect(html).toMatch(/<a[^>]*href="\/admin\/staff\/u2"[^>]*>สมชาย ใจดี<\/a>/);
    expect(button(html, "station-delete")).toContain('disabled=""');
  });

  it("enables delete when nothing blocks it", () => {
    const html = renderPanel(station);
    expect(button(html, "station-delete")).not.toContain('disabled=""');
  });
});

describe("ConfirmStationDialog", () => {
  it("asks to confirm the delete, naming the station with its province", () => {
    const html = wrap(
      <ConfirmStationDialog
        action="delete"
        station={station}
        onConfirm={() => Promise.resolve()}
        onClose={() => undefined}
      />,
    );
    expect(html).toContain('data-testid="station-delete-dialog"');
    expect(html).toContain("ลบสถานี กรุงเทพมหานคร (หมอชิต 2) ไหม");
    expect(button(html, "station-delete-confirm")).not.toContain('disabled=""');
  });
});
