import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { SkeletonList } from "./results-states";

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
