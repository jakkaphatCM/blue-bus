import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { tripsKeys } from "../api/keys";
import type { TripOpsView } from "../types";
import { tripView } from "../utils/test-trip";
import { TripPage } from "./trip-page";

function render(trip: TripOpsView): string {
  const client = new QueryClient();
  client.setQueryData(tripsKeys.detail(trip.id), trip);
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <TripPage tripId={trip.id} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("TripPage", () => {
  it("shows the header, the three boxes, the info card and the danger box (P1)", () => {
    const html = render(
      tripView({
        coverage: [
          { staffId: "u1", name: "สมชาย ใจดี", preset: "checker", via: "home_station" },
          { staffId: "u2", name: "วิภา สุขใจ", preset: "checker", via: "assigned" },
        ],
      }),
    );
    expect(html).toContain("08:00 → 20:00");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
    expect(html).toContain("จากตารางเดินรถ");
    expect(html).toContain('href="/admin/trips?date=2026-12-07"');
    expect(html).toContain("ขายแล้ว 18/24");
    expect(html).toContain("รอจ่าย 2 · จองค้าง 1 · บล็อก 0 · ว่าง 3");
    expect(html).toContain('data-testid="trip-edit-open"');
    expect(html).toContain('href="/admin/staff/u1"');
    expect(html).toContain('href="/admin/staff/u2"');
    expect(html).toContain("สถานีประจำ");
    expect(html).toContain("มอบหมาย");
    expect(html).toContain('data-testid="trip-cancel-open"');
    expect(html).not.toContain("การยกเลิกยังไม่เสร็จ");
  });

  it("links to the trip's bookings", () => {
    const html = render(tripView());
    expect(html).toContain('href="/admin/bookings?tripId=trip1"');
    expect(html).toContain("ดูการจอง");
  });

  it("shows the unfinished-cancel banner with ทำต่อ when bookings remain (P5)", () => {
    const html = render(
      tripView({
        status: "cancelled",
        cancellable: false,
        scheduleOverride: true,
        source: "override",
        unfinishedCancel: 3,
      }),
    );
    expect(html).toContain("การยกเลิกยังไม่เสร็จ");
    expect(html).toContain("เหลือการจองที่ยังไม่ได้ยกเลิก 3 รายการ");
    expect(html).toContain('data-testid="trip-cancel-resume"');
    expect(html).toContain("ทำต่อ");
    expect(html).toContain("แก้ด้วยมือ");
    expect(html).not.toContain('data-testid="trip-edit-open"');
    expect(html).not.toContain("ส่วนอันตราย");
  });

  it("drops the banner once the cancel finished", () => {
    const html = render(tripView({ status: "cancelled", cancellable: false, unfinishedCancel: 0 }));
    expect(html).not.toContain("การยกเลิกยังไม่เสร็จ");
    expect(html).toContain("ระบบไม่สร้างใหม่มาแทน");
  });

  it("flags an overdue trip in the header (P3)", () => {
    const html = render(tripView({ overdue: true, allowedSteps: ["departed"] }));
    expect(html).toContain('data-testid="trip-overdue"');
    expect(html).toContain("ยังไม่ปรับสถานะ");
  });
});
