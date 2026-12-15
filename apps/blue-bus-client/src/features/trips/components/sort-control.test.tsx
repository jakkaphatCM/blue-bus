import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import messages from "../../../../messages/th.json";
import { SortControl } from "./sort-control";

describe("SortControl", () => {
  it("select lists the four sorts in order and marks the current one", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={messages}>
        <SortControl sort="price-asc" onChange={vi.fn()} />
      </NextIntlClientProvider>,
    );
    const options = [...html.matchAll(/<option value="([^"]+)"([^>]*)>/g)];
    expect(options.map((m) => m[1])).toEqual(["dep-asc", "dep-desc", "price-asc", "price-desc"]);
    expect(options.filter((m) => m[2]?.includes("selected")).map((m) => m[1])).toEqual([
      "price-asc",
    ]);
    expect(html).toContain('data-testid="sort-select"');
    expect(html).toContain('data-testid="sort-open"');
  });
});
