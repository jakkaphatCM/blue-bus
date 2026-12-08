import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { legPanelId, LegTabs, type LegTab } from "./leg-tabs";

const TABS: LegTab[] = [
  { label: "ขาไป · 2 ที่", detail: "ศ. 11 ธ.ค. 21:00 · 2C, 2D", done: true, flagged: false },
  { label: "ขากลับ · 1/2", detail: "อา. 13 ธ.ค. 20:30", done: false, flagged: false },
];

function render(active: 0 | 1, tabs: LegTab[] = TABS): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <LegTabs active={active} tabs={tabs} onSelect={() => undefined} />
    </NextIntlClientProvider>,
  );
}

/** Each tab's opening tag and its whole markup. */
function tabsOf(html: string): { tag: string; html: string }[] {
  return [...html.matchAll(/(<button[^>]*role="tab"[^>]*>)([\s\S]*?)<\/button>/g)].map((m) => ({
    tag: m[1] ?? "",
    html: `${m[1] ?? ""}${m[2] ?? ""}`,
  }));
}

function attr(tag: string, name: string): string | undefined {
  return new RegExp(`\\s${name}="([^"]*)"`).exec(tag)?.[1];
}

describe("LegTabs", () => {
  it("is a tablist of two tabs", () => {
    const html = render(1);
    expect(html.match(/role="tablist"/g)).toHaveLength(1);
    const tabs = tabsOf(html);
    expect(tabs).toHaveLength(2);
    expect(tabs.map((t) => attr(t.tag, "data-testid"))).toEqual(["leg-tab-0", "leg-tab-1"]);
  });

  it("selects the active tab and takes only it into the tab order", () => {
    const [out, ret] = tabsOf(render(1));
    expect(attr(ret?.tag ?? "", "aria-selected")).toBe("true");
    expect(attr(ret?.tag ?? "", "tabindex")).toBe("0");
    expect(attr(out?.tag ?? "", "aria-selected")).toBe("false");
    expect(attr(out?.tag ?? "", "tabindex")).toBe("-1");
  });

  it("points each tab at its panel", () => {
    const tabs = tabsOf(render(0));
    expect(tabs.map((t) => attr(t.tag, "aria-controls"))).toEqual([legPanelId(0), legPanelId(1)]);
  });

  it("ticks a finished leg and shows the label and detail", () => {
    const [out, ret] = tabsOf(render(1));
    expect(out?.html).toContain("✓");
    expect(out?.html).toContain("ขาไป · 2 ที่");
    expect(out?.html).toContain("2C, 2D");
    expect(ret?.html).not.toContain("✓");
  });

  it("marks a leg that lost a seat with a visually hidden note", () => {
    const flagged: LegTab[] = [
      { label: "ขาไป · 2 ที่", detail: "", done: false, flagged: false },
      { label: "ขากลับ · 0/2", detail: "", done: false, flagged: true },
    ];
    const [out, ret] = tabsOf(render(0, flagged));
    expect(ret?.html).toMatch(/<span class="sr-only">มีที่นั่งหลุด<\/span>/);
    expect(out?.html).not.toContain("มีที่นั่งหลุด");
  });
});
