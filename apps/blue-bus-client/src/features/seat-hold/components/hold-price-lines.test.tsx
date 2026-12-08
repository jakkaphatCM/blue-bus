import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import type { Hold, HoldLeg } from "@/types/hold";
import { seatMap } from "../utils/test-fixtures";
import { HoldPriceLines } from "./hold-page";

const trip = seatMap().trip;
const leg = (id: string): HoldLeg => ({
  trip: { ...trip, id },
  seatNos: ["10C", "10D"],
  price: "550.00",
  subtotal: "1100.00",
});

function lines(legs: HoldLeg[]): string[] {
  const hold: Hold = { id: "H", expiresAt: "", serverTime: "", legs, total: "2200.00" };
  const html = renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <HoldPriceLines hold={hold} totalClass="text-xl" />
    </NextIntlClientProvider>,
  );
  return [...html.matchAll(/data-testid="price-line"[^>]*><span>([^<]*)<\/span>/g)].map(
    (m) => m[1] ?? "",
  );
}

describe("HoldPriceLines", () => {
  it("leaves a one-way line unlabelled", () => {
    expect(lines([leg("O")])).toEqual(["2 ที่ × ฿550.00"]);
  });

  it("leads each leg of a round trip with its name", () => {
    expect(lines([leg("O"), leg("R")])).toEqual(["เที่ยวไป 2 ที่ × ฿550.00", "เที่ยวกลับ 2 ที่ × ฿550.00"]);
  });
});
