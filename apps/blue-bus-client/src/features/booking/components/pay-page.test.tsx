import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { Order } from "@/types/order";
import messages from "../../../../messages/th.json";
import { orderFixture, pendingRoundTrip } from "../utils/test-fixtures";
import { OrderCancel } from "./order-cancel";
import { PaySummary } from "./pay-page";

function render(node: React.ReactNode) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );
}

describe("PaySummary", () => {
  it("lists each booking of a pending round trip with its leg and reference, then the total", () => {
    const html = render(<PaySummary order={pendingRoundTrip()} />);
    expect(html.match(/data-testid="pay-booking"/g)).toHaveLength(2);
    expect(html.match(/data-testid="pay-reference"/g)).toHaveLength(2);
    expect(html).toContain("ขาไป");
    expect(html).toContain("ขากลับ");
    expect(html.indexOf("BX7K2M")).toBeLessThan(html.indexOf("P4R9TB"));
    expect(html).toContain("6A, 6B");
    expect(html).toContain("3C, 3D");
    expect(html).toContain("฿2,600.00");
  });

  it("lists the outbound first even when the order lists it second", () => {
    const o = pendingRoundTrip();
    const html = render(<PaySummary order={{ ...o, bookings: [...o.bookings].reverse() }} />);
    expect(html.indexOf("BX7K2M")).toBeLessThan(html.indexOf("P4R9TB"));
  });

  it("keeps the one-way layout without leg chips", () => {
    const html = render(<PaySummary order={orderFixture()} />);
    expect(html.match(/data-testid="pay-booking"/g)).toHaveLength(1);
    expect(html.match(/data-testid="pay-reference"/g)).toHaveLength(1);
    expect(html).not.toContain("ขาไป");
    expect(html).toContain(messages.booking.outbound);
  });
});

describe("OrderCancel", () => {
  const cancel = (order: Order, awaiting = false) =>
    render(<OrderCancel order={order} awaiting={awaiting} onRefetch={() => undefined} />);

  it("offers to cancel both bookings of a round trip", () => {
    const html = cancel(pendingRoundTrip());
    expect(html).toContain('data-testid="order-cancel"');
    expect(html).toContain("ยกเลิกการจองทั้ง 2 รายการ");
  });

  it("offers to cancel the one booking of a one-way order", () => {
    expect(cancel(orderFixture())).toContain(messages.cancellation.unpaid.link);
  });

  it("waits for the payment result", () => {
    const html = cancel(pendingRoundTrip(), true);
    expect(html).not.toContain('data-testid="order-cancel"');
    expect(html).toContain(messages.cancellation.unpaid.awaiting);
  });
});
