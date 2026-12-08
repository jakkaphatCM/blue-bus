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

const confirmed = { status: "confirmed" as const, paymentStatus: "succeeded" as const };

describe("BookingSummaryCard", () => {
  it("labels each leg of a round trip with its chip, divided, and tags the trip type", () => {
    const base = summaryFixture(confirmed);
    const first = base.legs[0];
    if (!first) throw new Error("fixture has a leg");
    const html = render({
      ...base,
      legs: [
        first,
        {
          legIndex: 1,
          trip: {
            ...first.trip,
            id: "T2",
            departureAt: "2026-12-04T01:00:00Z",
            arrivalAt: "2026-12-04T03:00:00Z",
            origin: first.trip.destination,
            destination: first.trip.origin,
          },
        },
      ],
    });
    expect(html.match(/data-testid="booking-summary-leg"/g)).toHaveLength(2);
    expect(html).toContain('data-leg="outbound"');
    expect(html).toContain('data-leg="return"');
    expect(html).toContain(messages.ticket.leg.outbound);
    expect(html).toContain(messages.ticket.leg.return);
    expect(html).toContain("border-dashed");
    expect(html).toContain(messages.ticket.tripType.roundTrip);
  });

  it("shows a one-way booking without leg chips and tags it one-way", () => {
    const html = render(summaryFixture(confirmed));
    expect(html.match(/data-testid="booking-summary-leg"/g)).toHaveLength(1);
    expect(html).not.toContain("data-leg=");
    expect(html).toContain(messages.ticket.tripType.oneWay);
    expect(html).toContain('data-testid="booking-summary-tickets"');
  });
});
