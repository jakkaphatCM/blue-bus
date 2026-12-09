import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import type { ReplaceBookingAsk } from "../utils/replace-ask";
import { ReplaceBookingSheet } from "./replace-booking-sheet";

function render(ask: ReplaceBookingAsk, bookingSeats: string[][] | null = [["9A"]]): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <ReplaceBookingSheet
        ask={ask}
        bookingSeats={bookingSeats}
        busy={false}
        onConfirm={() => undefined}
        onClose={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

const base = { orderId: "o1", references: ["BX7K2M"], waitingPayment: false };

describe("ReplaceBookingSheet", () => {
  it("names one leg's new seats as before", () => {
    const html = render({ ...base, picks: [{ tripId: "A", seatNos: ["2C", "2D"] }] });
    expect(html).toContain("ต้องการจองที่นั่ง 2C, 2D แทนไหม");
    expect(html).toContain("(ที่นั่ง 9A)");
  });

  it("names a round trip's new seats per leg", () => {
    const html = render(
      {
        ...base,
        picks: [
          { tripId: "A", seatNos: ["2C", "2D"] },
          { tripId: "B", seatNos: ["2A", "2B"] },
        ],
      },
      null,
    );
    expect(html).toContain("ต้องการจองที่นั่ง ขาไป 2C, 2D · ขากลับ 2A, 2B แทนไหม");
  });

  it("names a round-trip booking's seats per leg", () => {
    const html = render(
      {
        ...base,
        picks: [
          { tripId: "A", seatNos: ["2C"] },
          { tripId: "B", seatNos: ["2A"] },
        ],
      },
      [
        ["9A", "9B"],
        ["8C", "8D"],
      ],
    );
    expect(html).toContain("(ที่นั่ง ขาไป 9A, 9B · ขากลับ 8C, 8D)");
  });

  it("lists both references of a pending round-trip order", () => {
    const html = render(
      {
        ...base,
        references: ["AAAAAA", "BBBBBB"],
        picks: [{ tripId: "A", seatNos: ["2C"] }],
      },
      null,
    );
    expect(html).toContain("AAAAAA");
    expect(html).toContain("BBBBBB");
    expect(html).toContain('href="/orders/o1/pay"');
  });

  it("names both references while the order's payment awaits its result", () => {
    const html = render({
      ...base,
      references: ["AAAAAA", "BBBBBB"],
      picks: [{ tripId: "A", seatNos: ["2C"] }],
      waitingPayment: true,
    });
    expect(html).toContain("AAAAAA, BBBBBB");
    expect(html).toContain('href="/orders/o1/pay"');
  });
});
