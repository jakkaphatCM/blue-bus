import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import messages from "../../../../messages/th.json";
import { DEFAULT_FILTERS, type TripFacets, type TripFilters } from "../utils/trip-filters";
import { FilterFields } from "./filter-fields";

const facets: TripFacets = {
  total: 8,
  windows: { morning: 3, afternoon: 2, evening: 2, night: 0 },
  busTypes: [
    { type: "standard", count: 3 },
    { type: "vip", count: 5 },
  ],
  priceBounds: { min: 450, max: 650 },
};

function render(
  props: Partial<{ filters: TripFilters; facets: TripFacets; variant: "panel" | "sheet" }> = {},
) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <FilterFields
        filters={props.filters ?? DEFAULT_FILTERS}
        facets={props.facets ?? facets}
        variant={props.variant ?? "panel"}
        onChange={vi.fn()}
      />
    </NextIntlClientProvider>,
  );
}

describe("FilterFields", () => {
  it("shows each window with its count", () => {
    const html = render();
    expect(html).toContain("เช้า");
    expect(html).toContain("05:00–11:59");
    expect(html).toContain("3");
    expect(html).toContain('data-testid="filter-window-evening"');
  });

  it("hides price when bounds are null", () => {
    const html = render({ facets: { ...facets, priceBounds: null } });
    expect(html).not.toContain("filter-min-price");
    expect(html).not.toContain("filter-max-price");
  });

  it("shows price inputs and the bounds hint", () => {
    const html = render();
    expect(html).toContain('data-testid="filter-min-price"');
    expect(html).toContain("ในผลนี้ 450–650 บาท");
  });

  it("hides bus types with one type present", () => {
    const html = render({ facets: { ...facets, busTypes: [{ type: "vip", count: 8 }] } });
    expect(html).not.toContain("filter-bus-");
    expect(render()).toContain('data-testid="filter-bus-vip"');
  });

  it("a zero-count window is not disabled", () => {
    const html = render();
    expect(html).toContain('data-testid="filter-window-night"');
    expect(html).not.toContain("disabled");
  });

  it("sheet variant renders chips", () => {
    const html = render({ variant: "sheet" });
    expect(html).toContain("เช้า · 3");
    expect(html).toContain("มาตรฐาน · 3");
  });

  it("switch reflects availableOnly", () => {
    const on = render({ filters: { ...DEFAULT_FILTERS, availableOnly: true } });
    expect(on).toMatch(
      /role="switch"[^>]*aria-checked="true"|aria-checked="true"[^>]*role="switch"/,
    );
    expect(render()).toContain('aria-checked="false"');
  });

  it("gives each option a clean accessible name", () => {
    const panel = render();
    expect(panel).toContain('aria-label="เช้า 05:00–11:59 3 เที่ยว"');
    expect(panel).toContain('aria-label="VIP 5 เที่ยว"');
    const sheet = render({ variant: "sheet" });
    expect(sheet).toContain('aria-label="เช้า 3 เที่ยว"');
    expect(sheet).toContain('aria-label="มาตรฐาน 3 เที่ยว"');
  });

  it("uses the facet bounds as price placeholders, values stay empty", () => {
    const html = render();
    expect(html).toContain('placeholder="450"');
    expect(html).toContain('placeholder="650"');
    expect(html).toContain('value=""');
  });
});
