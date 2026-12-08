import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { PriceLines, type PriceLine } from "./price-lines";

const OUT: PriceLine = { key: "O", count: 2, price: "550.00", subtotal: "1100.00" };
const RET: PriceLine = { key: "R", count: 2, price: "550.00", subtotal: "1100.00" };

function lines(list: PriceLine[]): string[] {
  const html = renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <PriceLines lines={list} total="2200.00" totalLabel="รวม" />
    </NextIntlClientProvider>,
  );
  return [...html.matchAll(/data-testid="price-line"[^>]*><span>([^<]*)<\/span>/g)].map(
    (m) => m[1] ?? "",
  );
}

describe("PriceLines", () => {
  it("leaves a one-leg line unlabelled", () => {
    expect(lines([OUT])).toEqual(["2 ที่ × ฿550.00"]);
  });

  it("leads each of two legs with its label, outbound first", () => {
    expect(lines([OUT, RET])).toEqual(["เที่ยวไป 2 ที่ × ฿550.00", "เที่ยวกลับ 2 ที่ × ฿550.00"]);
  });
});
