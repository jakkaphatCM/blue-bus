import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { tripsKeys } from "../api/keys";
import type { TripOpsView } from "../types";
import { seatMap } from "../utils/test-seat-map";
import { tripView } from "../utils/test-trip";
import { TripSeatsPage } from "./trip-seats-page";

function render(trip: TripOpsView): string {
  const client = new QueryClient();
  client.setQueryData(tripsKeys.detail(trip.id), trip);
  client.setQueryData(tripsKeys.seats(trip.id), seatMap());
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <TripSeatsPage tripId={trip.id} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("TripSeatsPage", () => {
  it("shows the back link, the title, the route and bus, and the counts as chips (S1)", () => {
    const html = render(tripView());
    expect(html).toContain('href="/admin/trips/trip1"');
    expect(html).toContain("เที่ยว 08:00 → 20:00");
    expect(html).toContain("จัดการที่นั่ง");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
    for (const chip of ["ขายแล้ว 1", "รอจ่าย 1", "ลูกค้ากำลังเลือก 1", "บล็อก 1", "ว่าง 2"]) {
      expect(html).toContain(chip);
    }
    expect(html).toContain('data-testid="seat-actions"');
    expect(html).toContain('aria-pressed="false"');
    expect(html).not.toContain('data-testid="seats-read-only"');
  });

  it("shows a departed trip's map read-only, without selection or action bar", () => {
    const html = render(tripView({ status: "departed" }));
    expect(html).toContain('data-testid="seats-read-only"');
    expect(html).not.toContain('data-testid="seat-actions"');
    expect(html).not.toContain("aria-pressed");
  });
});
