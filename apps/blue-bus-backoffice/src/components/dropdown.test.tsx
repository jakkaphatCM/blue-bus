import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { Dropdown, type DropdownProps } from "./dropdown";

const OPTIONS = [
  { value: "", label: "ทุกเส้นทาง" },
  { value: "r1", label: "A → B", content: "a → B", group: "กรุงเทพมหานคร" },
];

const html = (props: Partial<DropdownProps> = {}) =>
  renderToStaticMarkup(
    <Dropdown
      aria-label="เส้นทาง"
      data-testid="route"
      value="r1"
      options={OPTIONS}
      onChange={() => undefined}
      {...props}
    />,
  );

describe("Dropdown", () => {
  it("is a collapsed select-only combobox showing the chosen label", () => {
    const out = html();
    expect(out).toMatch(/<button[^>]*role="combobox"/);
    expect(out).toMatch(/<button[^>]*aria-haspopup="listbox"/);
    expect(out).toMatch(/<button[^>]*aria-expanded="false"/);
    expect(out).toMatch(/<button[^>]*aria-label="เส้นทาง"/);
    expect(out).toMatch(/<button[^>]*data-testid="route"/);
    expect(out).toContain(">A → B</span>");
    // The menu is rendered only while open.
    expect(out).not.toContain('role="listbox"');
    expect(out).not.toMatch(/aria-activedescendant/);
  });
  it("shows the placeholder, muted, when the value matches no option", () => {
    const out = html({ value: "gone", placeholder: "เลือกเส้นทาง" });
    expect(out).toMatch(/<span class="[^"]*text-muted[^"]*">เลือกเส้นทาง<\/span>/);
  });
  it("passes id, aria and disabled to the trigger and classes to their places", () => {
    const out = html({
      id: "f",
      "aria-invalid": true,
      "aria-describedby": "err",
      disabled: true,
      className: "on-trigger",
      wrapperClassName: "on-wrapper",
    });
    expect(out).toMatch(/^<div class="[^"]*on-wrapper/);
    expect(out).toMatch(/<button[^>]*id="f"/);
    expect(out).toMatch(/<button[^>]*aria-invalid="true"/);
    expect(out).toMatch(/<button[^>]*aria-describedby="err"/);
    expect(out).toMatch(/<button[^>]*disabled=""/);
    expect(out).toMatch(/<button[^>]*class="[^"]*on-trigger/);
  });
});
