import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { Schedule } from "../types";
import { SlotRow } from "./slot-row";

const station = (id: string, province: string, nameTh: string) => ({
  id,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});

const base: Schedule = {
  id: "sch1",
  route: {
    id: "r1",
    origin: station("a", "กรุงเทพมหานคร", "หมอชิต 2"),
    destination: station("b", "เชียงใหม่", "อาเขต"),
    active: true,
  },
  departureTime: "21:00",
  arrivalTime: "06:30",
  durationMinutes: 570,
  arrivesNextDay: true,
  weekdays: [1, 2, 3, 4, 5, 6, 7],
  tripsPerWeek: 7,
  bus: {
    id: "b1",
    plate: "10-1003 กรุงเทพมหานคร",
    type: "standard",
    capacity: 40,
    status: "active",
  },
  price: "620.00",
  active: true,
  gaps: [],
  outdatedTrips: [],
};

function render(schedule: Schedule): string {
  const noop = () => undefined;
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <SlotRow
          schedule={schedule}
          onEdit={noop}
          onDisable={noop}
          onDelete={noop}
          onEnabled={noop}
        />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("SlotRow", () => {
  it("shows the times with (+1 วัน), every day, trips per week, the full plate and price", () => {
    const html = render(base);
    expect(html).toContain("21:00 → 06:30");
    expect(html).toContain("(+1 วัน)");
    expect(html).toContain("ทุกวัน");
    expect(html).toContain("7 รอบ/สัปดาห์");
    expect(html).toContain('<b class="font-bold">10-1003</b>');
    expect(html).toContain("กรุงเทพมหานคร");
    expect(html).toContain("฿620.00");
    expect(html).toContain('aria-checked="true"');
  });

  it("draws one chip per weekday with the off days dashed", () => {
    const html = render({ ...base, weekdays: [1, 2, 3, 4, 5], tripsPerWeek: 5 });
    expect(html).toContain("จ.–ศ.");
    expect(html.match(/border-dashed/g)).toHaveLength(2);
  });

  it("words gaps per reason and kept trips, with the slot time only when the time did not change", () => {
    const html = render({
      ...base,
      gaps: [
        { date: "2026-12-11", reason: "bus_busy" },
        { date: "2026-12-12", reason: "bus_busy" },
      ],
      outdatedTrips: [
        { date: "2026-12-08", tripId: "t1", reasons: ["price"] },
        { date: "2026-12-09", tripId: "t2", reasons: ["time"] },
      ],
    });
    expect(html).toContain("2 วันไม่มีเที่ยว: ศ. 11 ธ.ค., ส. 12 ธ.ค. (รถมีเที่ยวอื่นเวลาเดียวกัน)");
    expect(html).toContain(
      "2 เที่ยวยังเป็นแบบเดิมเพราะมีผู้จอง: อ. 8 ธ.ค. 21:00 (ราคาเดิม), พ. 9 ธ.ค. (เวลาเดิม)",
    );
  });

  it("mutes a switched-off slot", () => {
    const html = render({ ...base, active: false });
    expect(html).toContain('aria-checked="false"');
    expect(html).toContain("bg-surface-muted");
    expect(html).toContain("ปิดอยู่");
  });
});
