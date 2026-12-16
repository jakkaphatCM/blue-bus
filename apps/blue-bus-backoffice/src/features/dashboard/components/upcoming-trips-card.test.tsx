import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { DashboardTrip } from "../types";
import { UpcomingTripsCard } from "./upcoming-trips-card";

/** 14:32 on Friday 11 Dec 2026, Asia/Bangkok. */
const SERVER_TIME = "2026-12-11T07:32:00Z";

const station = (province: string, nameTh: string) => ({
  id: nameTh,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});
const MOCHIT = station("กรุงเทพมหานคร", "หมอชิต 2");
const CHONBURI = station("ชลบุรี", "บขส. ชลบุรี");

const trip = (
  id: string,
  departureAt: string,
  seatsSold: number,
  capacity: number,
): DashboardTrip => ({
  id,
  departureAt,
  arrivalAt: departureAt,
  status: "scheduled",
  origin: MOCHIT,
  destination: CHONBURI,
  busPlate: "11-1104 กรุงเทพมหานคร",
  seatsSold,
  capacity,
});

const TRIPS = [
  trip("01TRIPA", "2026-12-11T07:45:00Z", 32, 40), // 14:45 today
  trip("01TRIPB", "2026-12-11T08:00:00Z", 32, 32), // 15:00 today, full
  trip("01TRIPC", "2026-12-11T23:00:00Z", 6, 32), // 06:00 Sat 12 Dec
  trip("01TRIPD", "2026-12-12T23:30:00Z", 4, 40), // 06:30 Sun 13 Dec
];

const render = (trips: DashboardTrip[]) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <UpcomingTripsCard trips={trips} serverTime={SERVER_TIME} />
    </NextIntlClientProvider>,
  );

const textOf = (html: string) =>
  html
    .replace(/<[^>]*>/g, " ")
    .replace(/\s+/g, " ")
    .trim();

/** Each trip row's markup, in order (from its opening tag to the next row). */
const rows = (html: string) => html.split(/(?=<a [^>]*data-testid="dashboard-trip")/).slice(1);

describe("UpcomingTripsCard", () => {
  it("links each row to its trip page and the header to all trips", () => {
    const html = render(TRIPS);
    expect(rows(html)).toHaveLength(4);
    rows(html).forEach((row, i) => {
      const tag = /^<a [^>]*>/.exec(row)?.[0] ?? "";
      expect(tag).toContain(`href="/admin/trips/${TRIPS[i]?.id ?? ""}"`);
    });
    expect(html).toMatch(/<a[^>]*href="\/admin\/trips"[^>]*>เที่ยวรถทั้งหมด ›<\/a>/);
  });

  it("shows the Bangkok time, the plate, and the route with provinces on two lines", () => {
    const row = rows(render(TRIPS))[0] ?? "";
    expect(textOf(row)).toContain("14:45");
    expect(row).toContain("11-1104");
    expect(row).toMatch(/<span class="block[^"]*">กรุงเทพมหานคร \(หมอชิต 2\)<\/span>/);
    expect(row).toMatch(/<span class="block[^"]*">.*→.*ชลบุรี \(บขส\. ชลบุรี\)<\/span>/);
  });

  it("splits the plate into the number and the province, each on its own unbroken line", () => {
    const row = rows(render(TRIPS))[0] ?? "";
    expect(row).toMatch(/<span class="[^"]*whitespace-nowrap[^"]*">11-1104<\/span>/);
    expect(row).toMatch(/<span class="[^"]*whitespace-nowrap[^"]*">กรุงเทพมหานคร<\/span>/);
  });

  it("puts a day separator before the first trip of each later day", () => {
    const text = textOf(render(TRIPS));
    const tomorrow = text.indexOf("พรุ่งนี้ · เสาร์ 12 ธ.ค.");
    const later = text.indexOf("อาทิตย์ 13 ธ.ค.");
    expect(tomorrow).toBeGreaterThan(text.indexOf("15:00"));
    expect(tomorrow).toBeLessThan(text.indexOf("06:00"));
    expect(later).toBeGreaterThan(text.indexOf("06:00"));
    expect(later).toBeLessThan(text.indexOf("06:30"));
    expect(text).not.toContain("พรุ่งนี้ · อาทิตย์");
  });

  it("starts with a separator when the first trip is not today", () => {
    const text = textOf(render(TRIPS.slice(2)));
    expect(text.indexOf("พรุ่งนี้ · เสาร์ 12 ธ.ค.")).toBeLessThan(text.indexOf("06:00"));
  });

  it("marks a sold-out trip: the full style on desktop and เต็ม on mobile", () => {
    const [open, full] = rows(render(TRIPS));
    expect(full).toContain("32/32");
    expect(full).toContain("bg-pending");
    expect(full).toContain("เต็ม");
    expect(open).toContain("32/40");
    expect(open).not.toContain("bg-pending");
    expect(open).not.toContain("เต็ม");
  });

  it("says there is no upcoming trip when the list is empty", () => {
    const html = render([]);
    expect(textOf(html)).toContain("ไม่มีเที่ยวรถที่กำลังจะออก");
    expect(rows(html)).toHaveLength(0);
  });
});
