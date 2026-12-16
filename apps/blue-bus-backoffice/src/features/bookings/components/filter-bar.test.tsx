import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { BookingFilters } from "../utils/filters";
import { FilterBar } from "./filter-bar";

const EMPTY: BookingFilters = {
  q: "",
  status: null,
  paymentStatus: null,
  tripId: null,
  from: null,
  to: null,
  page: 1,
};

const trip = {
  id: "t1",
  departureAt: "2026-12-12T01:30:00Z",
  origin: {
    id: "a",
    nameTh: "หมอชิต 2",
    nameEn: null,
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "ถนนทดสอบ",
  },
  destination: {
    id: "b",
    nameTh: "บขส. 2",
    nameEn: null,
    province: "เชียงใหม่",
    provinceEn: null,
    address: "ถนนทดสอบ",
  },
};

const render = (filters: BookingFilters, selectedTrip: typeof trip | null = null) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <FilterBar
        filters={filters}
        today="2026-12-11"
        selectedTrip={selectedTrip}
        onChange={() => undefined}
      />
    </NextIntlClientProvider>,
  );

describe("FilterBar", () => {
  it("hides the clear control while no filter is set, even with a search", () => {
    const html = render({ ...EMPTY, q: "สมชาย" });
    expect(html).not.toContain('data-testid="booking-filters-clear"');
    expect(html).toContain('value="สมชาย"');
    expect(html).not.toContain('data-testid="booking-filter-count"');
  });

  it("shows the clear control once a filter is set", () => {
    const html = render({ ...EMPTY, q: "สมชาย", status: "confirmed", page: 3 });
    expect(html).toContain('data-testid="booking-filters-clear"');
    expect(html).toContain("ล้างตัวกรอง");
  });

  it("counts the active filters on the mobile filter button and lists them as chips", () => {
    const html = render({ ...EMPTY, status: "confirmed", paymentStatus: "refund_required" });
    expect(html).toMatch(/data-testid="booking-filter-count"[^>]*>2</);
    expect(html).toContain('data-testid="booking-chip-status"');
    expect(html).toContain("การชำระเงิน: ต้องคืนเงิน");
  });

  it("shows the chosen travel dates in Thai", () => {
    const html = render({ ...EMPTY, from: "2026-12-12", to: "2026-12-18" });
    expect(html).toContain("12 ธ.ค. 69");
    expect(html).toContain("18 ธ.ค. 69");
  });

  it("shows the selected trip's route and time, or all trips when none", () => {
    expect(render(EMPTY)).toContain("ทุกเที่ยว");
    const html = render({ ...EMPTY, tripId: "t1" }, trip);
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (บขส. 2)");
    expect(html).toContain("ส. 12 ธ.ค. 69 · 08:30");
  });
});
