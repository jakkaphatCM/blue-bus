import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { SeatCounts } from "../types";
import { TripSeatsBox } from "./trip-seats-box";

const seats: SeatCounts = {
  sold: 15,
  pendingPayment: 2,
  held: 1,
  blocked: 2,
  free: 4,
  capacity: 24,
};

function render(s: SeatCounts): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <TripSeatsBox tripId="T1" seats={s} />
    </NextIntlClientProvider>,
  );
}

describe("TripSeatsBox", () => {
  it("shows the blocked count in the breakdown", () => {
    expect(render(seats)).toContain("รอจ่าย 2 · จองค้าง 1 · บล็อก 2 · ว่าง 4");
  });

  it("draws blocked seats as a striped bar segment of the capacity", () => {
    expect(render(seats)).toContain('class="seat-stripes" style="width:8.333333333333332%"');
  });

  it("links to the seats page of the trip", () => {
    const html = render(seats);
    expect(html).toContain('href="/admin/trips/T1/seats"');
    expect(html).toContain("จัดการที่นั่ง");
  });
});
