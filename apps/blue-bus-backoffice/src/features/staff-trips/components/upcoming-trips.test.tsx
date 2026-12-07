import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffTripView } from "../types";
import { staffTrip } from "../utils/test-staff-trip";
import { UpcomingTrips } from "./upcoming-trips";

const render = (trips: StaffTripView[]) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <UpcomingTrips trips={trips} />
    </NextIntlClientProvider>,
  );

describe("UpcomingTrips", () => {
  it("renders day groups with sold counts and links to the trip page", () => {
    const html = render([
      staffTrip({ id: "a", departureAt: "2026-12-08T01:00:00Z" }),
      staffTrip({ id: "b b", departureAt: "2026-12-08T17:30:00Z", seatsSold: 2 }),
    ]);
    expect(html).toContain("เที่ยวถัดไป");
    expect(html).toContain("7 วันข้างหน้า");
    expect(html).toContain('href="/staff/trips/a"');
    expect(html).toContain('href="/staff/trips/b%20b"');
    expect(html).toContain("ขาย 18/24");
    expect(html).toContain("ขาย 2/24");
    expect(html.replace(/<[^>]+>/g, "")).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
    expect(html.match(/data-testid="upcoming-day"/g)).toHaveLength(2);
    expect(html).not.toContain("<button");
  });

  it("heads each day without the year", () => {
    const html = render([
      staffTrip({ id: "a", departureAt: "2026-12-08T01:00:00Z" }),
      staffTrip({ id: "b", departureAt: "2026-12-09T01:00:00Z" }),
    ]);
    expect(html).toContain("อ. 8 ธ.ค.");
    expect(html).toContain("พ. 9 ธ.ค.");
    expect(html).not.toContain("2569");
  });

  it("uses one desktop table with a full-width header row per day", () => {
    const html = render([
      staffTrip({ id: "a", departureAt: "2026-12-08T01:00:00Z" }),
      staffTrip({ id: "b", departureAt: "2026-12-08T06:00:00Z" }),
      staffTrip({ id: "c", departureAt: "2026-12-09T01:00:00Z" }),
    ]);
    expect(html.match(/<table/g)).toHaveLength(1);
    expect(html.match(/data-testid="upcoming-day-rows"/g)).toHaveLength(2);
    expect(html.match(/<th scope="rowgroup" colSpan="6"/g)).toHaveLength(2);
    const table = /<table[\s\S]*<\/table>/.exec(html)?.[0] ?? "";
    expect(table.match(/data-testid="staff-trip-row"/g)).toHaveLength(3);
    expect(table).toContain(">ขาย</th>");
    expect(table).not.toContain("<button");
  });

  it("hides itself when empty", () => {
    expect(render([])).toBe("");
  });
});
