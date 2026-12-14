import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { paidBookingFixture } from "../utils/test-fixtures";
import { ticketCards } from "../utils/ticket-view";
import { ETicketCard } from "./e-ticket-card";

describe("ETicketCard", () => {
  it("shows the boarding and drop-off addresses under the route", () => {
    const booking = paidBookingFixture();
    const [card] = ticketCards(booking);
    if (!card) throw new Error("fixture has no ticket");
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
        <ETicketCard card={card} reference={booking.reference} />
      </NextIntlClientProvider>,
    );
    expect(html).toContain(messages.common.stops.boarding);
    expect(html).toContain(messages.common.stops.dropOff);
    expect(html).toContain("A road");
    expect(html).toContain("B road");
    expect(html.indexOf('data-testid="ticket-route"')).toBeLessThan(html.indexOf("A road"));
  });
});
