import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { TripSummary } from "@/types/trip";
import messages from "../../../../messages/th.json";
import { RoundTripBar } from "./round-trip-bar";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};
const base: TripSummary = {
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

describe("RoundTripBar", () => {
  const html = renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <RoundTripBar outbound={base} ret={{ ...base, id: "R", price: "650.00" }} />
    </NextIntlClientProvider>,
  );
  it("is a bar fixed to the bottom at every width", () => {
    expect(html).toContain('data-testid="round-trip-bar"');
    expect(html).toContain("<aside");
    expect(html).toContain("fixed inset-x-0 bottom-0");
    expect(html).not.toContain("lg:sticky");
  });
  it("shows the legs, the per-seat total and the CTA to the seat page", () => {
    expect(html).toContain("/ ที่นั่ง");
    expect(html).toContain("1,500");
    expect(html).toContain('href="/trips/O/seats?return=R"');
  });
});
