import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { summaryFixture } from "../utils/test-fixtures";
import { BookingSummaryCard } from "./booking-summary-card";

function render(summary: ReturnType<typeof summaryFixture>) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      <BookingSummaryCard
        summary={summary}
        tab="upcoming"
        receivedAt={Date.parse(summary.serverTime)}
        onExpired={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

const confirmed = {
  status: "confirmed" as const,
  paymentStatus: "succeeded" as const,
  pendingOrder: null,
};

const LEG_WORDS = ["ขาไป", "ขากลับ", "เที่ยวไป", "เที่ยวกลับ", "ไป-กลับ", "เที่ยวเดียว"];

describe("BookingSummaryCard", () => {
  it("links a pending booking's payment to its order's pay page", () => {
    const html = render(summaryFixture({ orderId: "o1" }));
    expect(html).toContain('data-testid="booking-summary-pay"');
    expect(html).toContain('href="/orders/o1/pay"');
    expect(html).toContain(messages.myBookings.payNow);
    expect(html).not.toContain("/bookings/B1/pay");
  });

  it("names the other booking a pending order pays together with (O11)", () => {
    const html = render(
      summaryFixture({
        total: "1300.00",
        pendingOrder: { total: "2600.00", others: [{ reference: "P4R9TB", total: "1300.00" }] },
      }),
    );
    expect(html).toContain('data-testid="booking-summary-pay-together"');
    expect(html).toContain("ชำระรวมกับ P4R9TB ที่ซื้อพร้อมกัน");
    expect(html).toContain("฿1,300.00");
    expect(html).not.toContain("฿2,600.00");
  });

  it("names no other booking on a one-way pending order", () => {
    const html = render(summaryFixture());
    expect(html).not.toContain('data-testid="booking-summary-pay-together"');
  });

  it("shows a confirmed booking as one trip with no leg label and no trip-type tag", () => {
    const html = render(summaryFixture(confirmed));
    expect(html.match(/data-testid="booking-summary-leg"/g)).toHaveLength(1);
    expect(html).not.toContain("booking-summary-trip-type");
    expect(html).not.toContain("data-leg=");
    for (const word of LEG_WORDS) expect(html).not.toContain(word);
    expect(html).toContain('data-testid="booking-summary-tickets"');
  });

  it("names the booking whose trip cancel cancelled this one with its order (W2)", () => {
    const leg = summaryFixture().legs[0];
    if (!leg) throw new Error("fixture has no leg");
    const html = render(
      summaryFixture({
        status: "cancelled",
        paymentStatus: "expired",
        pendingOrder: null,
        cancellationReason: "trip_cancelled",
        tripCancelled: false,
        cancelledWith: { id: "B2", reference: "RJ33ZR", trip: leg.trip },
      }),
    );
    expect(html).toContain(messages.cancellation.cancelled.withOrderShortTitle);
    expect(html).toContain("RJ33ZR");
    expect(html).toContain(messages.cancellation.cancelled.operatorUnpaidBody);
    expect(html).not.toContain(messages.cancellation.cancelled.withOrderTitle);
  });
});
