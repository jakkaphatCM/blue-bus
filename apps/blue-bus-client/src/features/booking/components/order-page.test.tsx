import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { Order } from "@/types/order";
import en from "../../../../messages/en.json";
import messages from "../../../../messages/th.json";
import { lateRefund, paidRoundTrip, tripCancelled } from "../utils/test-fixtures";
import { OrderDetails } from "./order-page";

function render(order: Order, locale: "th" | "en" = "th") {
  return renderToStaticMarkup(
    <NextIntlClientProvider
      locale={locale}
      messages={locale === "th" ? messages : en}
      timeZone="Asia/Bangkok"
    >
      <OrderDetails order={order} />
    </NextIntlClientProvider>,
  );
}

/** The order's booking cards, in order, as markup. */
function cards(html: string): string[] {
  return html.split('data-testid="order-booking"').slice(1);
}

/** `paidRoundTrip` after the operator cancelled BX7K2M's trip: that booking refunded on its own. */
function paidOneTripCancelled(): Order {
  const base = paidRoundTrip();
  return {
    ...base,
    bookings: base.bookings.map((b, i) =>
      i === 0
        ? {
            ...b,
            status: "cancelled" as const,
            cancellationReason: "trip_cancelled" as const,
            tripCancelled: true,
            refund: { amount: "1300.00", refundedAt: "2026-12-02T19:00:00Z" },
          }
        : b,
    ),
  };
}

describe("OrderDetails", () => {
  it("lists each booking of a paid round trip with a link to it and the order total", () => {
    const html = render(paidRoundTrip());
    expect(html.match(/data-testid="order-booking"/g)).toHaveLength(2);
    expect(html).toContain("BX7K2M");
    expect(html).toContain("P4R9TB");
    expect(html).toContain('href="/bookings/B1"');
    expect(html).toContain('href="/bookings/B2"');
    expect(html).toContain("฿2,600.00");
    expect(html).toContain('data-testid="order-paid-alert"');
    expect(html).toContain('data-testid="payment-attempts"');
  });

  it("names no leg once the order is paid", () => {
    const html = render(paidRoundTrip());
    for (const leg of ["ขาไป", "ขากลับ", "เที่ยวไป", "เที่ยวกลับ"]) {
      expect(html).not.toContain(leg);
    }
  });

  it("explains the refund of a late success for the whole order", () => {
    const html = render(lateRefund());
    expect(html).toContain('data-testid="order-refund-alert"');
    expect(html).toContain("฿2,600.00");
    expect(html).toContain("6A, 6B, 3C, 3D");
    expect(html).not.toContain('data-testid="order-paid-alert"');
    expect(html).toContain('data-testid="order-reselect"');
  });

  it("explains the trip-cancel refund for the whole order", () => {
    const html = render(tripCancelled());
    expect(html).toContain('data-testid="order-trip-cancel-alert"');
    expect(html).not.toContain('data-testid="order-refund-alert"');
    expect(html).toContain(messages.order.searchTrips);
  });

  it("marks only the booking whose own trip was cancelled as the operator's (O7)", () => {
    const [out, ret] = cards(render(tripCancelled()));
    expect(out).toContain(messages.booking.status.cancelledOperator);
    expect(ret).not.toContain(messages.booking.status.cancelledOperator);
    expect(ret).toContain(messages.booking.status.cancelled);
  });

  it("marks the operator's cancel on that card alone in a paid order", () => {
    const [out, ret] = cards(render(paidOneTripCancelled()));
    expect(out).toContain(messages.booking.status.cancelledOperator);
    expect(ret).toContain(messages.booking.status.confirmed);
    expect(ret).not.toContain(messages.booking.status.cancelledOperator);
  });

  it("stops promising ready tickets once a booking was cancelled after payment", () => {
    const html = render(paidOneTripCancelled());
    const alert = html.split('data-testid="order-paid-alert"')[1]?.split("</div>")[0] ?? "";
    expect(alert).toContain("เมื่อ 01:32 น. · ภายหลังยกเลิก 1 รายการ");
    expect(alert).not.toContain("ชำระเงินเมื่อ");
    expect(alert).not.toContain("ตั๋วโดยสารพร้อมแล้ว");
    expect(render(paidRoundTrip())).toContain("ตั๋วโดยสารพร้อมแล้ว");
    expect(render(paidOneTripCancelled(), "en")).toContain(
      "at 01:32 · 1 booking was cancelled later.",
    );
  });

  it("says when the order was placed and how many bookings it has (O4)", () => {
    expect(render(paidRoundTrip())).toContain("สั่งซื้อเมื่อ พฤ. 3 ธ.ค. 2569 01:30 น. · การจอง 2 รายการ");
  });

  it("counts seats in English with a plural", () => {
    const base = paidRoundTrip();
    const one = {
      ...base,
      bookings: base.bookings.map((b) => ({ ...b, seats: b.seats.slice(0, 1), total: "650.00" })),
    };
    const html = render(one, "en");
    expect(html).toContain("BX7K2M · 1 seat × ฿650.00");
    expect(html).not.toContain("1 seats");
    expect(render(base, "en")).toContain("BX7K2M · 2 seats × ฿650.00");
  });
});
