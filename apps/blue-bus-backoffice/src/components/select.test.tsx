import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { Select } from "./select";

describe("Select", () => {
  const html = (props: Partial<Parameters<typeof Select>[0]> = {}) =>
    renderToStaticMarkup(
      <Select aria-label="route" data-testid="route" defaultValue="b" {...props}>
        <option value="a">A</option>
        <option value="b">B</option>
      </Select>,
    );

  it("draws its own chevron, hidden from assistive tech and clicks", () => {
    const out = html();
    expect(out).toContain("<svg");
    expect(out).toContain('aria-hidden="true"');
    expect(out).toContain("pointer-events-none");
    expect(out).toContain("appearance-none");
  });
  it("passes props and options through to the select", () => {
    const out = html({ disabled: true, id: "x", "aria-invalid": true });
    expect(out).toMatch(/<select[^>]*aria-label="route"/);
    expect(out).toMatch(/<select[^>]*data-testid="route"/);
    expect(out).toMatch(/<select[^>]*disabled/);
    expect(out).toMatch(/<select[^>]*id="x"/);
    expect(out).toMatch(/<select[^>]*aria-invalid="true"/);
    expect(out).toContain("<option");
  });
  it("puts className on the select and wrapperClassName on the wrapper", () => {
    const out = html({ className: "on-select", wrapperClassName: "on-wrapper" });
    expect(out).toMatch(/^<div class="[^"]*on-wrapper/);
    expect(out).toMatch(/<select[^>]*class="[^"]*on-select/);
  });
});
