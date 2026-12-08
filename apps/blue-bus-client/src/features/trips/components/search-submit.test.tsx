import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { SearchSubmit } from "./search-submit";

describe("SearchSubmit", () => {
  it("spins, is disabled and busy while a search runs", () => {
    const html = renderToStaticMarkup(<SearchSubmit label="ค้นหา" busy />);
    expect(html).toContain('data-testid="search-submit-spinner"');
    expect(html).toContain("animate-spin");
    expect(html).toContain('disabled=""');
    expect(html).toContain('aria-busy="true"');
    expect(html).toContain("ค้นหา");
  });

  it("shows only the label when idle", () => {
    const html = renderToStaticMarkup(<SearchSubmit label="ค้นหา" busy={false} />);
    expect(html).not.toContain("search-submit-spinner");
    expect(html).not.toContain('disabled=""');
    expect(html).not.toContain("aria-busy");
  });
});
