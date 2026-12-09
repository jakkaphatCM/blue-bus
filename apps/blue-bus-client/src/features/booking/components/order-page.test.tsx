import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { Order } from "@/types/order";
import messages from "../../../../messages/th.json";
import { lateRefund, paidRoundTrip, tripCancelled } from "../utils/test-fixtures";
import { OrderDetails } from "./order-page";

function render(order: Order) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      <OrderDetails order={order} />
    </NextIntlClientProvider>,
  );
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
});
