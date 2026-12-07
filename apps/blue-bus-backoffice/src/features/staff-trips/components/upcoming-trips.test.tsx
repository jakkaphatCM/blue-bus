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

  it("hides itself when empty", () => {
    expect(render([])).toBe("");
  });
});
