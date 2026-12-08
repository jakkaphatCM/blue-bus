import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import type { TripSummary } from "@/types/trip";
import { RoundTripSteps } from "./round-trip-steps";

const station = { id: "S", nameTh: "ก", nameEn: null, province: "ข" };
const out: TripSummary = {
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

function render(outbound: TripSummary | null, returnPending = false) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <RoundTripSteps
        date="2026-12-11"
        returnDate="2026-12-13"
        outbound={outbound}
        returnPending={returnPending}
      />
    </NextIntlClientProvider>,
  );
}

describe("RoundTripSteps", () => {
  it("marks step 1 current while no outbound is chosen", () => {
    const html = render(null);
    expect(html).toContain('data-testid="round-trip-steps"');
    expect(html.match(/aria-current="step"/g)).toHaveLength(1);
    const step1 = html.indexOf('data-step="1"');
    const step2 = html.indexOf('data-step="2"');
    expect(html.slice(step1, step2)).toContain('aria-current="step"');
    expect(html).not.toContain("✓");
  });
  it("shows a check and the outbound date and time once chosen", () => {
    const html = render(out);
    expect(html).toContain("✓");
    expect(html).toContain("21:00");
    expect(html).toContain("ธ.ค.");
    const step2 = html.indexOf('data-step="2"');
    expect(html.slice(step2)).toContain('aria-current="step"');
  });
  it("adds choose-one to step 2 while no return is chosen", () => {
    expect(render(out, true)).toContain("เลือก 1 เที่ยว");
    expect(render(out, false)).not.toContain("เลือก 1 เที่ยว");
    expect(render(null, true)).not.toContain("เลือก 1 เที่ยว");
  });
});
