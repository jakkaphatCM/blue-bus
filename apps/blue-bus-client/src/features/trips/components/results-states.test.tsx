import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import messages from "../../../../messages/th.json";
import { NoMatchResults, SkeletonList } from "./results-states";

describe("SkeletonList", () => {
  it("renders three card-shaped placeholders marked busy", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={messages}>
        <SkeletonList />
      </NextIntlClientProvider>,
    );
    expect(html).toContain('data-testid="trip-results-loading"');
    expect(html).toContain('aria-busy="true"');
    expect(html).toContain(`aria-label="${messages.trips.loading}"`);
    expect(html.match(/<li /g)).toHaveLength(3);
  });
});

describe("NoMatchResults", () => {
  it("names the day's total and offers clear", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={messages}>
        <NoMatchResults total={8} onClear={vi.fn()} />
      </NextIntlClientProvider>,
    );
    expect(html).toContain("ไม่มีเที่ยวที่ตรงกับตัวกรอง");
    expect(html).toContain("8");
    expect(html).toContain('data-testid="trip-results-no-match"');
    expect(html).toContain('data-testid="no-match-clear"');
  });
});
