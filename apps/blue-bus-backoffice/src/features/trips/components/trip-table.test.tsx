import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { AdminTrip } from "../types";
import { TripCard } from "./trip-card";
import { TripTable } from "./trip-table";

const station = (province: string, nameTh: string) => ({
  id: nameTh,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});
const trip: AdminTrip = {
  id: "t1",
  departureAt: "2026-12-06T13:00:00Z",
  arrivalAt: "2026-12-06T22:30:00Z",
  status: "scheduled",
  origin: station("กรุงเทพมหานคร", "หมอชิต 2"),
  destination: station("เชียงราย", "บขส. 2"),
  busPlate: "11-1103 กรุงเทพมหานคร",
  assignable: true,
  notAssignableReason: null,
  assigned: false,
  coveredByHomeStation: false,
  routeId: "r1",
  price: "650.00",
  bookingOpen: false,
  seatsSold: 12,
  capacity: 24,
  scheduleId: null,
  scheduleOverride: false,
  overdue: false,
};

const wrap = (node: React.ReactNode) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      {node}
    </NextIntlClientProvider>,
  );

describe("TripTable", () => {
  const html = wrap(<TripTable trips={[trip]} busTypes={new Map([[trip.busPlate, "vip"]])} />);
  it("shows full station labels, the plate with its type and sold/capacity", () => {
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → เชียงราย (บขส. 2)");
    expect(html).toContain("11-1103");
    expect(html).toContain("VIP");
    expect(html).toContain("12/24");
  });
  it("reads a scheduled trip with booking closed as ปิดจอง, one-off as สร้างเอง, with +1 วัน", () => {
    expect(html).toContain("ปิดจอง");
    expect(html).toContain("สร้างเอง");
    expect(html).toContain("+1 วัน");
    expect(html).toContain("20:00");
    expect(html).toContain("05:30");
  });
  it("marks a timetable trip ตารางเดินรถ", () => {
    const card = wrap(
      <TripCard trip={{ ...trip, scheduleId: "s1", bookingOpen: true }} type="vip" />,
    );
    expect(card).toContain("ตารางเดินรถ");
    expect(card).toContain("ตามกำหนด");
    expect(card).toContain("ขายแล้ว 12/24");
  });
  it("links each row and card to the trip page (P11)", () => {
    expect(html).toContain('href="/admin/trips/t1"');
    expect(wrap(<TripCard trip={trip} type="vip" />)).toContain('href="/admin/trips/t1"');
  });
  it("flags an overdue trip and marks a hand-edited slot trip แก้ด้วยมือ (P11)", () => {
    const edited = { ...trip, scheduleId: "s1", scheduleOverride: true, overdue: true };
    for (const out of [
      wrap(<TripTable trips={[edited]} busTypes={new Map()} />),
      wrap(<TripCard trip={edited} type={undefined} />),
    ]) {
      expect(out).toContain("เลยเวลาออก");
      expect(out).toContain('data-source="override"');
      expect(out).toContain("แก้ด้วยมือ");
    }
    expect(html).not.toContain("เลยเวลาออก");
  });
});
