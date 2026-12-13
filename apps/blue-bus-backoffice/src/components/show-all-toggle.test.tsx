import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import en from "../../messages/en.json";
import th from "../../messages/th.json";
import { ShowAllToggle } from "./show-all-toggle";

function render(expanded: boolean, locale: "th" | "en" = "th"): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider
      locale={locale}
      messages={locale === "th" ? th : en}
      timeZone="Asia/Bangkok"
    >
      <ShowAllToggle expanded={expanded} total={42} controls="list" onToggle={() => undefined} />
    </NextIntlClientProvider>,
  );
}

describe("ShowAllToggle", () => {
  it("offers to show every row with the total while collapsed", () => {
    const html = render(false);
    expect(html).toMatch(/<button[^>]*aria-expanded="false"[^>]*>แสดงทั้งหมด \(42\)<\/button>/);
    expect(html).toContain('aria-controls="list"');
    expect(render(false, "en")).toContain(">Show all (42)</button>");
  });

  it("offers to collapse the list again once expanded", () => {
    expect(render(true)).toMatch(/<button[^>]*aria-expanded="true"[^>]*>แสดงน้อยลง<\/button>/);
    expect(render(true, "en")).toContain(">Show less</button>");
  });
});
