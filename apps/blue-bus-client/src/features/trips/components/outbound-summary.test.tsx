import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { LegChip } from "@/components/leg-chip";
import type { TripSummary } from "@/types/trip";
import messages from "../../../../messages/th.json";
import { OutboundSummary } from "./outbound-summary";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};
const trip: TripSummary = {
  id: "O",
  departureAt: "2026-12-11T21:00:00+07:00",
  arrivalAt: "2026-12-12T06:30:00+07:00",
  price: "850.00",
  busType: "vip",
  layout: "2-1",
  origin: station,
  destination: station,
  seatsLeft: 4,
  capacity: 24,
};

describe("leg pills on the results", () => {
  it("draws the collapsed outbound's ขาไป as the seat page's outbound chip", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={messages}>
        <OutboundSummary trip={trip} changeHref="/trips" />
      </NextIntlClientProvider>,
    );
    const chip = renderToStaticMarkup(
      <LegChip tone="outbound" className="px-2">
        ขาไป
      </LegChip>,
    );
    expect(html).toContain(chip);
  });

  it("uses the brand tokens for the outbound and the return tokens for the return", () => {
    const out = renderToStaticMarkup(<LegChip tone="outbound">ขาไป</LegChip>);
    const ret = renderToStaticMarkup(<LegChip tone="return">ขากลับ</LegChip>);
    expect(out).toContain("bg-brand-subtle text-brand-subtle-foreground");
    expect(ret).toContain("bg-return-subtle text-return-foreground");
    expect(out).toContain("rounded-full");
  });
});
