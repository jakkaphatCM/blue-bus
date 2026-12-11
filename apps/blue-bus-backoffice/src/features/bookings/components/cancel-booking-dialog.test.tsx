import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { BookingDetail, CancellationRequestView } from "../types";
import { bookingDetail } from "../utils/test-booking";
import {
  AlreadyCancelledNotice,
  CancelBookingDialog,
  CancelledNotice,
} from "./cancel-booking-dialog";

function wrap(node: React.ReactNode): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        {node}
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

const noop = () => undefined;

function render(booking: BookingDetail): string {
  return wrap(
    <CancelBookingDialog
      booking={booking}
      onClose={noop}
      onDone={noop}
      onAlreadyCancelled={noop}
    />,
  );
}

function request(status: CancellationRequestView["status"]): CancellationRequestView {
  return {
    id: "req1",
    status,
    reason: "illness_emergency",
    note: null,
    createdAt: "2026-12-10T00:05:00Z",
    decidedAt: null,
    decisionNote: null,
  };
}

function withRequest(status: CancellationRequestView["status"]): BookingDetail {
  const booking = bookingDetail();
  return { ...booking, cancellation: { ...booking.cancellation, request: request(status) } };
}

const REQUEST_LINE = "คำขอยกเลิกที่รออยู่จะถูกอนุมัติไปด้วย";

describe("CancelBookingDialog (X1)", () => {
  const html = render(bookingDetail());

  it("asks with the reference in the title", () => {
    expect(html).toContain('data-testid="cancel-booking-dialog"');
    expect(html).toContain("ยกเลิกการจอง BX7K2M ไหม");
  });

  it("names the refund, the seats and the email", () => {
    expect(html).toContain("คืนเงิน <b>฿1,300.00</b> ให้ลูกค้า (จำลอง)");
    expect(html).toContain("ที่นั่ง 3A, 3B ว่างให้คนอื่นจองทันที ตั๋วทุกใบใช้ไม่ได้");
    expect(html).toContain("ส่งอีเมลแจ้ง somchai@example.com");
  });

  it("says the pending request is approved too only when one is pending", () => {
    expect(html).not.toContain(REQUEST_LINE);
    expect(render(withRequest("pending"))).toContain(REQUEST_LINE);
    for (const status of ["approved", "rejected", "withdrawn", "lapsed"] as const) {
      expect(render(withRequest(status))).not.toContain(REQUEST_LINE);
    }
  });

  it("has the note field with its label, counter and the warning", () => {
    expect(html).toContain("เหตุผล (ลูกค้าไม่เห็น)");
    expect(html).toContain('data-testid="cancel-booking-note"');
    expect(html).toContain("0 / 500");
    // A newly shown note error is announced.
    expect(html).toMatch(/<span[^>]*role="alert"[^>]*data-testid="cancel-booking-note-error"/);
    expect(html).toContain("ยกเลิกแล้วย้อนกลับไม่ได้");
  });

  it("offers the danger action and the safe way out", () => {
    expect(html).toMatch(/data-testid="cancel-booking-confirm"[^>]*>ยกเลิกการจอง</);
    expect(html).toMatch(/data-testid="cancel-booking-keep"[^>]*>ไม่ใช่ตอนนี้</);
    expect(html).toContain("bg-danger");
    // Idle: neither button is disabled yet.
    expect(html).not.toContain('disabled=""');
  });
});

describe("CancelBookingDialog when the booking stops being cancellable", () => {
  it("shows the X2 reason and stops offering confirm", () => {
    const html = render(bookingDetail({ adminCancel: { allowed: false, reason: "departed" } }));
    expect(html).toContain('data-testid="cancel-booking-error"');
    expect(html).toContain("ยกเลิกไม่ได้: เที่ยวรถออกเดินทางแล้ว");
    expect(html).toMatch(/<button[^>]*data-testid="cancel-booking-confirm"[^>]*disabled=""/);
    expect(html).not.toMatch(/<button[^>]*data-testid="cancel-booking-keep"[^>]*disabled=""/);
  });
});

describe("CancelBookingDialog when the booking was cancelled by someone else", () => {
  it("never shows the not_confirmed text and offers no confirm", () => {
    const html = render(
      bookingDetail({
        status: "cancelled",
        cancellationReason: "admin",
        adminCancel: { allowed: false, reason: "not_confirmed" },
      }),
    );
    expect(html).not.toContain('data-testid="cancel-booking-error"');
    expect(html).not.toContain("ยกเลิกไม่ได้");
    expect(html).toMatch(/<button[^>]*data-testid="cancel-booking-confirm"[^>]*disabled=""/);
  });
});

describe("CancelledNotice (X3)", () => {
  it("confirms the cancel with the refund", () => {
    const html = wrap(<CancelledNotice amount="540.00" />);
    expect(html).toContain("ยกเลิกการจองแล้ว คืนเงิน ฿540.00 และส่งอีเมลแจ้งลูกค้าแล้ว");
    expect(html).toContain('role="status"');
  });

  it("can take focus: the opener is gone once the booking is cancelled", () => {
    expect(wrap(<CancelledNotice amount="540.00" />)).toMatch(
      /data-testid="booking-cancelled-notice"[^>]*tabindex="-1"|tabindex="-1"[^>]*data-testid="booking-cancelled-notice"/,
    );
  });
});

describe("AlreadyCancelledNotice", () => {
  const html = wrap(<AlreadyCancelledNotice />);

  it("says the booking was already cancelled, without X3's refund and email", () => {
    expect(html).toContain('data-testid="booking-already-cancelled-notice"');
    expect(html).toContain("การจองนี้ถูกยกเลิกไปแล้ว");
    expect(html).not.toContain("คืนเงิน");
    expect(html).not.toContain("ส่งอีเมล");
  });

  it("is a neutral, focusable status", () => {
    expect(html).toContain('role="status"');
    expect(html).toContain("bg-brand-subtle");
    expect(html).toContain('tabindex="-1"');
  });
});
