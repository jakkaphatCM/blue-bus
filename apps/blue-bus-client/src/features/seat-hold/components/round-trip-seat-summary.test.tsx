import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { seatMap } from "../utils/test-fixtures";
import { RoundTripSeatSummary, type RoundTripLegSummary } from "./round-trip-seat-summary";

const trip = { ...seatMap().trip, price: "850.00" };

function legs(out: string[], ret: string[]): [RoundTripLegSummary, RoundTripLegSummary] {
  return [
    { trip, seatNos: out, bookable: true },
    { trip: { ...trip, id: "T2" }, seatNos: ret, bookable: true },
  ];
}

function render([out, ret]: [RoundTripLegSummary, RoundTripLegSummary], activeTab: 0 | 1): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      <RoundTripSeatSummary
        legs={[out, ret]}
        activeTab={activeTab}
        busy={false}
        mine={false}
        onNext={() => undefined}
        onContinue={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

/** The CTA's opening tag and label. */
function cta(html: string): { tag: string; label: string } {
  const m = /(<button[^>]*data-testid="seat-(?:continue|next-leg)"[^>]*>)([\s\S]*?)<\/button>/.exec(
    html,
  );
  return { tag: m?.[1] ?? "", label: m?.[2] ?? "" };
}

describe("RoundTripSeatSummary", () => {
  it("sums both legs in the bar", () => {
    const html = render(legs(["2C", "2D"], ["2A"]), 1);
    expect(html).toContain('data-testid="round-trip-seat-summary"');
    expect(html).toContain("ขาไป 2 ที่ · ขากลับ 1/2");
    expect(html).toContain("฿2,550");
  });

  it("waits on the return tab until the return has as many seats", () => {
    const { tag, label } = cta(render(legs(["2C", "2D"], ["2A"]), 1));
    expect(tag).toContain('data-testid="seat-continue"');
    expect(tag).toMatch(/\sdisabled=""/);
    expect(label).toBe("เลือกอีก 1 ที่");
  });

  it("moves on to the return from the outbound tab", () => {
    const { tag, label } = cta(render(legs(["2C", "2D"], []), 0));
    expect(tag).toContain('data-testid="seat-next-leg"');
    expect(tag).not.toMatch(/\sdisabled=""/);
    expect(label).toBe("ถัดไป: เลือกที่นั่งขากลับ");
  });

  it("continues once both legs have the same count", () => {
    const { tag, label } = cta(render(legs(["2C", "2D"], ["2A", "2B"]), 1));
    expect(tag).toContain('data-testid="seat-continue"');
    expect(tag).not.toMatch(/\sdisabled=""/);
    expect(label).toBe("ดำเนินการต่อ");
  });

  it("waits for more outbound seats when a loss left the return with more", () => {
    const html = render(legs(["2C"], ["2A", "2B"]), 1);
    const { tag, label } = cta(html);
    expect(tag).toContain('data-testid="seat-continue"');
    expect(tag).toMatch(/\sdisabled=""/);
    expect(label).toBe("เลือกที่นั่งขาไปอีก 1 ที่");
    expect(html).toContain("ขาไป 1/2 ที่ · ขากลับ 2 ที่");
  });

  it("asks for outbound seats even when the loss left none", () => {
    const { tag, label } = cta(render(legs([], ["2A"]), 1));
    expect(tag).toMatch(/\sdisabled=""/);
    expect(label).toBe("เลือกที่นั่งขาไปอีก 1 ที่");
  });
});
