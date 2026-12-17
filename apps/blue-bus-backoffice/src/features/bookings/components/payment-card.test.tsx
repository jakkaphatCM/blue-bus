import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { PAYMENT_STATUSES, type BookingDetail } from "../types";
import { bookingDetail } from "../utils/test-booking";
import { PaymentCard } from "./payment-card";

const wrap = (booking: BookingDetail) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <PaymentCard booking={booking} />
    </NextIntlClientProvider>,
  );

const WARNING = 'data-testid="payment-refund-warning"';

/** D3: the order expired at 09:23:51 and the money arrived at 09:24:00. */
const late = bookingDetail({
  status: "expired",
  paymentStatus: "refund_required",
  latestPaymentStatus: "refund_required",
  expiresAt: "2026-12-11T02:23:51Z",
  confirmedAt: null,
  tickets: [],
  order: { id: "o1", total: "1300.00", others: [] },
  attempts: [
    {
      id: "p1",
      status: "refund_required",
      amount: "1300.00",
      failureReason: null,
      createdAt: "2026-12-11T02:23:30Z",
      resolvedAt: "2026-12-11T02:24:00Z",
      late: true,
      gateway: "simulator",
      gatewayChargeId: null,
      gatewayFailureCode: null,
    },
  ],
});

describe("PaymentCard", () => {
  it("shows the booking's own total, the shared-order notice and the attempts newest first (D1)", () => {
    const html = wrap(bookingDetail());
    expect(html).toContain("การชำระเงิน");
    expect(html).toContain("สำเร็จ");
    expect(html).toContain("ยอดการจองนี้");
    expect(html).toContain("฿1,300.00");
    expect(html).toContain("คำสั่งซื้อเดียวกับ");
    expect(html).toContain('href="/admin/bookings/01JBOOKING0000000000000002"');
    expect(html).toContain("Q4TN8C");
    expect(html).toContain("จ่ายครั้งเดียว ฿2,600.00");
    expect(html).toContain("ความพยายามชำระเงิน (2)");
    expect(html.indexOf("ครั้งที่ 2 · ฿2,600.00")).toBeLessThan(html.indexOf("ครั้งที่ 1 · ฿2,600.00"));
    expect(html).toContain("11 ธ.ค. 69 09:14 · บัตรถูกปฏิเสธ");
    expect(html).not.toContain(WARNING);
  });

  it("has no shared-order notice for a one-way order", () => {
    const html = wrap(bookingDetail({ order: { id: "o1", total: "1300.00", others: [] } }));
    expect(html).not.toContain("คำสั่งซื้อเดียวกับ");
  });

  it("explains a late payment that must be refunded (D3)", () => {
    const html = wrap(late);
    expect(html).toContain(WARNING);
    expect(html).toContain("ต้องคืนเงิน");
    expect(html).toContain(
      "เงินเข้ามาหลังหมดเวลาชำระ (11 ธ.ค. 69 09:24 · เกินมา 9 วินาที) การจองนี้จึงไม่ได้ยืนยัน ต้องคืนเงิน ฿1,300.00 ให้ลูกค้า (จำลอง)",
    );
    expect(html).toContain("ส่ง 11 ธ.ค. 69 09:23 · ผลกลับ 09:24");
    expect(html).not.toContain("คืนเงินแล้ว");
  });

  it("explains a refund_required attempt that was not late", () => {
    const html = wrap({
      ...late,
      attempts: late.attempts.map((a) => ({ ...a, late: false })),
    });
    expect(html).toContain(WARNING);
    expect(html).toContain("เงินเข้าแล้วแต่ยืนยันการจองไม่ได้ ต้องคืนเงิน ฿1,300.00 ให้ลูกค้า (จำลอง)");
  });

  it("shows the D3 warning only for refund_required", () => {
    for (const status of PAYMENT_STATUSES) {
      const html = wrap({ ...late, paymentStatus: status });
      expect(html.includes(WARNING), status).toBe(status === "refund_required");
    }
  });

  it("says when there is no attempt yet", () => {
    const html = wrap(
      bookingDetail({ status: "pending_payment", paymentStatus: "pending", attempts: [] }),
    );
    expect(html).toContain("ยังไม่มีการชำระเงิน");
  });
});

describe("PaymentCard below md (D-m)", () => {
  const mobileLine = (html: string) =>
    /<p data-testid="payment-summary-mobile" class="(?:[^"]*\s)?md:hidden(?:\s[^"]*)?">([^<]*)<\/p>/.exec(
      html,
    )?.[1];
  const FULL = /data-testid="payment-full" class="(?:[^"]*\s)?max-md:hidden(?:\s|")/;

  it("condenses the attempts to one line with the latest status and time", () => {
    const html = wrap(bookingDetail());
    expect(mobileLine(html)).toBe("ความพยายาม 2 ครั้ง · ล่าสุดสำเร็จ 11 ธ.ค. 69 09:15");
  });

  it("puts the shared-order notice and the attempt rows in the md+ block only", () => {
    const html = wrap(bookingDetail());
    const full = FULL.exec(html);
    expect(full).not.toBeNull();
    const start = full?.index ?? -1;
    expect(html.indexOf('data-testid="payment-shared-order"')).toBeGreaterThan(start);
    expect(html.indexOf("ครั้งที่ 1 · ฿2,600.00")).toBeGreaterThan(start);
    expect(html.indexOf("ยอดการจองนี้")).toBeLessThan(start);
  });

  it("keeps the D3 warning outside the md+ block, so mobile shows it too", () => {
    const html = wrap(late);
    const start = FULL.exec(html)?.index ?? -1;
    expect(start).toBeGreaterThan(-1);
    expect(html.indexOf(WARNING)).toBeGreaterThan(-1);
    expect(html.indexOf(WARNING)).toBeLessThan(start);
    expect(mobileLine(html)).toBe("ความพยายาม 1 ครั้ง · ล่าสุดต้องคืนเงิน 11 ธ.ค. 69 09:24");
  });

  it("says there is no payment yet on mobile too", () => {
    const html = wrap(
      bookingDetail({ status: "pending_payment", paymentStatus: "pending", attempts: [] }),
    );
    expect(mobileLine(html)).toBe("ยังไม่มีการชำระเงิน");
  });
});

describe("PaymentCard gateway data", () => {
  const omise = bookingDetail({
    attempts: [
      {
        id: "p1",
        status: "failed",
        amount: "1300.00",
        failureReason: "expired_card",
        createdAt: "2026-12-11T02:13:50Z",
        resolvedAt: "2026-12-11T02:14:00Z",
        late: false,
        gateway: "omise",
        gatewayChargeId: "chrg_test_5abc",
        gatewayFailureCode: "expired_card",
      },
    ],
    gatewayRefunds: [
      {
        id: "r1",
        amount: "650.00",
        status: "pending",
        gatewayRefundId: null,
        lastError: "stale",
        createdAt: "2026-12-11T03:00:00Z",
      },
      {
        id: "r2",
        amount: "650.00",
        status: "succeeded",
        gatewayRefundId: "rfnd_test_1",
        lastError: null,
        createdAt: "2026-12-11T03:01:00Z",
      },
      {
        id: "r3",
        amount: "1300.00",
        status: "failed",
        gatewayRefundId: null,
        lastError: "charge not found",
        createdAt: "2026-12-11T03:02:00Z",
      },
    ],
  });

  it("shows the charge id, the raw failure code and the translated reason", () => {
    const html = wrap(omise);
    expect(html).toContain("chrg_test_5abc");
    expect(html).toContain("บัตรหมดอายุ");
    expect(html).toContain("รหัสจากเกตเวย์: expired_card");
  });

  it("lists a refund row per status and shows lastError only for failed", () => {
    const html = wrap(omise);
    expect(html).toContain("กำลังคืนเงิน");
    expect(html).toContain("คืนเงินแล้ว");
    expect(html).toContain("คืนเงินไม่สำเร็จ");
    expect(html).toContain("rfnd_test_1");
    expect(html).toContain("สาเหตุ: charge not found");
    expect(html).not.toContain("stale");
  });

  it("hides the refunds section and the charge id for a simulator booking", () => {
    const html = wrap(bookingDetail());
    expect(html).not.toContain("payment-gateway-refunds");
    expect(html).not.toContain("payment-charge-id");
  });
});
