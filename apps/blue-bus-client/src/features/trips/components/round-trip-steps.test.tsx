import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import type { TripSummary } from "@/types/trip";
import { RoundTripSteps } from "./round-trip-steps";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};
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
  it("puts the step name on one line and the detail on a second line, never truncated", () => {
    const html = render(out, true);
    expect(html).not.toContain("truncate");
    // Each step's detail line, as text.
    const details = [
      ...html.matchAll(/data-testid="step-detail"[^>]*>([\s\S]*?)<\/span><\/li>/g),
    ].map((m) => m[1]?.replace(/<[^>]*>/g, ""));
    expect(details).toHaveLength(2);
    expect(details[0]).toMatch(/ธ\.ค\. · 21:00$/);
    expect(details[1]).toMatch(/ธ\.ค\. 2569 · เลือก 1 เที่ยว$/);
    // The date and "· เลือก 1 เที่ยว" each wrap as one piece on a narrow phone.
    expect(html).toMatch(/<span class="whitespace-nowrap">[^<]*ธ\.ค\. 2569<\/span>/);
    expect(html).toContain('<span class="whitespace-nowrap">· เลือก 1 เที่ยว</span>');
    const step1 = html.slice(html.indexOf('data-step="1"'), html.indexOf('data-step="2"'));
    expect(step1).toMatch(/✓ .*1 .*เที่ยวไป/);
    expect(step1.indexOf("เที่ยวไป")).toBeLessThan(step1.indexOf("step-detail"));
    expect(step1).toContain("bg-success-subtle");
  });
  it("shows the outbound date on step 1 before a choice", () => {
    const html = render(null);
    const step1 = html.slice(html.indexOf('data-step="1"'), html.indexOf('data-step="2"'));
    expect(step1).toContain("เที่ยวไป");
    expect(step1).toContain("2569");
    expect(step1).not.toContain("bg-success-subtle");
  });
  it("adds choose-one to step 2 while no return is chosen", () => {
    expect(render(out, true)).toContain("เลือก 1 เที่ยว");
    expect(render(out, false)).not.toContain("เลือก 1 เที่ยว");
    expect(render(null, true)).not.toContain("เลือก 1 เที่ยว");
  });
});
