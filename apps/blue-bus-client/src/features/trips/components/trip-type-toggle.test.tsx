import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { TripTypeToggle } from "./trip-type-toggle";

function render(value: "round" | "one-way") {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <TripTypeToggle value={value} onChange={() => undefined} />
    </NextIntlClientProvider>,
  );
}

describe("TripTypeToggle", () => {
  it("renders two enabled radios with round checked, round first", () => {
    const html = render("round");
    expect(html).not.toContain("disabled");
    expect(html).not.toContain("จะเปิดให้จอง");
    const round = html.indexOf('data-testid="trip-type-round"');
    const one = html.indexOf('data-testid="trip-type-one-way"');
    expect(round).toBeGreaterThan(-1);
    expect(round).toBeLessThan(one);
    expect(html.slice(round, one)).toContain('checked=""');
    expect(html.slice(one)).not.toContain('checked=""');
    expect(html.indexOf("ไป-กลับ")).toBeLessThan(html.indexOf("เที่ยวเดียว"));
  });
});
