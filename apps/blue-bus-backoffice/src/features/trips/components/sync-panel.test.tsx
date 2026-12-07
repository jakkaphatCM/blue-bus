import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { SyncReport } from "../types";
import { SyncPanel, type SyncAction } from "./sync-panel";

const empty: SyncReport = {
  created: 0,
  removed: 0,
  repriced: 0,
  kept: [],
  skipped: [],
  unassigned: [],
};

function render(report: SyncReport, action: SyncAction = "saved"): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <SyncPanel sync={{ routeId: "r1", action, report }} onDismiss={() => undefined} />
    </NextIntlClientProvider>,
  );
}

describe("SyncPanel", () => {
  it("heads with the action and the created and removed counts", () => {
    const html = render({ ...empty, created: 10, removed: 3 });
    expect(html).toContain("บันทึกแล้ว · สร้าง 10 เที่ยว · นำออก 3 เที่ยว");
    expect(html).not.toContain("ปรับราคา");
    expect(html).not.toContain("คงไว้แบบเดิม");
  });

  it("adds repriced trips when there are some", () => {
    expect(render({ ...empty, repriced: 2 }, "deleted")).toContain(
      "ลบรอบแล้ว · สร้าง 0 เที่ยว · นำออก 0 เที่ยว · ปรับราคา 2 เที่ยว",
    );
  });

  it("lists kept trips with a link to that day in the trip list, and skipped days", () => {
    const html = render({
      ...empty,
      kept: [
        // 14:00Z is 21:00 in Bangkok on Tuesday 8 Dec 2026.
        {
          tripId: "t1",
          date: "2026-12-08",
          departureAt: "2026-12-08T14:00:00Z",
          seatsSold: 12,
          reasons: ["price"],
        },
      ],
      skipped: [{ date: "2026-12-11", reason: "bus_busy" }],
      unassigned: [{ date: "2026-12-09", tripId: "t2", staffName: "สมชาย ใจดี" }],
    });
    expect(html).toContain("คงไว้แบบเดิมเพราะมีผู้จอง (1)");
    expect(html).toContain("อ. 8 ธ.ค. 21:00 · ขายแล้ว 12 ที่ · ราคาเดิม");
    expect(html).toContain('href="/admin/trips?date=2026-12-08&amp;routeId=r1"');
    expect(html).toContain("สร้างไม่ได้ (1)");
    expect(html).toContain("ศ. 11 ธ.ค. · รถมีเที่ยวอื่นเวลาเดียวกัน");
    expect(html).toContain("พ. 9 ธ.ค. · สมชาย ใจดี");
  });
});
