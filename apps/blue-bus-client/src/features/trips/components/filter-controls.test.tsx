import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import messages from "../../../../messages/th.json";
import type { UseTripFilters } from "../hooks/use-trip-filters";
import { DEFAULT_FILTERS, tripFacets } from "../utils/trip-filters";
import { FilterControls } from "./filter-controls";

function state(activeCount: number): UseTripFilters {
  return {
    filters: DEFAULT_FILTERS,
    effective: { ...DEFAULT_FILTERS, sort: "price-desc" },
    facets: tripFacets([]),
    visible: [],
    activeCount,
    setFilters: vi.fn(),
    clear: vi.fn(),
  };
}

function render(props: Partial<Parameters<typeof FilterControls>[0]>) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <FilterControls leg="out" state={state(0)} sidebar {...props} />
    </NextIntlClientProvider>,
  );
}

function filterButton(html: string): string {
  return /<button[^>]*data-testid="filter-open"[^>]*>/.exec(html)?.[0] ?? "";
}

describe("FilterControls", () => {
  it("beside a side bar the filter button exists below lg only", () => {
    expect(filterButton(render({ sidebar: true }))).toContain("lg:hidden");
    expect(filterButton(render({ leg: "ret", sidebar: false }))).not.toContain("lg:hidden");
  });
  it("the filter button announces its dialog", () => {
    expect(filterButton(render({}))).toContain('aria-haspopup="dialog"');
  });
  it("shows the effective sort, the active count and the summary", () => {
    const html = render({ state: state(2), summary: "แสดง 1 จาก 3 เที่ยว" });
    expect(html).toContain('<option value="price-desc" selected="">');
    expect(html).toContain("ตัวกรอง (2)");
    expect(html).toContain("แสดง 1 จาก 3 เที่ยว");
  });
  it("mounts the sheet's fields only while it is open", () => {
    const html = render({});
    expect(html).toContain('data-testid="filter-sheet"');
    expect(html).not.toContain('data-testid="filter-show"');
  });
});
