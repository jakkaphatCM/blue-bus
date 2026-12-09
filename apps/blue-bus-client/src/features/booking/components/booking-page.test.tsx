import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import type { Booking } from "@/types/booking";
import messages from "../../../../messages/th.json";
import { bookingFixture, paidBookingFixture } from "../utils/test-fixtures";
import { BookingDetails } from "./booking-page";

// The server render has no clock: give a pending booking a running countdown.
vi.mock("@/hooks/use-countdown", () => ({
  useCountdown: (deadline: unknown) =>
    deadline ? { ms: 462_000, text: "07:42", tone: "active", progress: 0.77 } : null,
}));

function render(booking: Booking) {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
        <BookingDetails
          booking={booking}
          receivedAt={Date.parse(booking.serverTime)}
          onRefetch={() => undefined}
        />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

const LEG_WORDS = ["ขาไป", "ขากลับ", "เที่ยวไป", "เที่ยวกลับ"];

function hrefsOf(html: string, testId: string): string[] {
  const re = new RegExp(`<a[^>]*data-testid="${testId}"[^>]*>`, "g");
  return [...html.matchAll(re)].map((m) => /href="([^"]*)"/.exec(m[0])?.[1] ?? "");
}

/** A paid booking of a round-trip order: its own 1300.00 out of the order's 2600.00. */
function paidOfRoundTrip(): Booking {
  return { ...paidBookingFixture(), reference: "K7M2QX" };
}

describe("BookingDetails", () => {
  it("shows a paid booking's own share and links to its order's payment (O9A)", () => {
    const html = render(paidOfRoundTrip());
    // From lg in the side card; on mobile inside the trip card (O9A).
    expect(hrefsOf(html, "booking-order-link")).toEqual(["/orders/o1"]);
    expect(hrefsOf(html, "booking-order-link-mobile")).toEqual(["/orders/o1"]);
    expect(html).toContain(messages.booking.viewPayment);
    expect(html).toContain("฿1,300.00");
    expect(html).not.toContain("฿2,600.00");
    expect(html).not.toContain('data-testid="payment-attempts"');
    expect(html).toContain(messages.booking.tripCaption);
    for (const word of LEG_WORDS) expect(html).not.toContain(word);
  });

  it("sends a pending booking to its order's pay page with the order total (O8)", () => {
    const html = render({
      ...bookingFixture(),
      reference: "K7M2QX",
      total: "1300.00",
      pendingOrder: { total: "2600.00", others: [{ reference: "P4R9TB", total: "1300.00" }] },
    });
    expect(hrefsOf(html, "booking-pay")).toEqual(["/orders/o1/pay"]);
    expect(html).toContain("ชำระเงิน ฿2,600.00");
    expect(html).toContain("การจองนี้ ฿1,300.00 + P4R9TB ฿1,300.00");
    expect(html).toContain('data-testid="booking-timer"');
    expect(html).not.toContain('data-testid="cancel-booking-open"');
    expect(html).not.toContain('data-testid="payment-attempts"');
  });

  it("asks a one-way pending booking for its own total and names no other booking", () => {
    const html = render({
      ...bookingFixture(),
      total: "1300.00",
      pendingOrder: { total: "1300.00", others: [] },
    });
    expect(html).toContain("ชำระเงิน ฿1,300.00");
    expect(html).not.toContain("การจองนี้");
  });

  it("shows a booking cancelled on its own with its own refund (O10)", () => {
    const paid = paidOfRoundTrip();
    const html = render({
      ...paid,
      reference: "P4R9TB",
      status: "cancelled",
      paymentStatus: "refunded",
      latestPaymentStatus: "succeeded",
      refund: { amount: "1300.00", refundedAt: "2026-12-02T19:00:00Z" },
      cancelledAt: "2026-12-02T19:00:00Z",
      cancellationReason: "request_approved",
      tickets: paid.tickets.map((t) => ({ ...t, status: "cancelled" as const, qrToken: null })),
    });
    expect(html).toContain('data-testid="booking-refunded"');
    expect(html).toContain("คืนเงินแล้ว (จำลอง)");
    expect(html).toContain("฿1,300.00");
    expect(html).not.toContain("฿2,600.00");
    expect(hrefsOf(html, "booking-order-link")).toEqual(["/orders/o1"]);
    for (const word of LEG_WORDS) expect(html).not.toContain(word);
  });

  it("points an expired booking owed a refund at its order", () => {
    const html = render({
      ...bookingFixture(),
      status: "expired",
      paymentStatus: "refund_required",
      latestPaymentStatus: "refund_required",
      pendingOrder: null,
    });
    expect(html).toContain('data-testid="booking-refund-alert"');
    expect(hrefsOf(html, "booking-order-link")).toEqual(["/orders/o1"]);
    expect(html).not.toContain('data-testid="payment-attempts"');
  });

  /** A pending booking cancelled by a trip cancel, never charged. */
  function tripCancel(tripCancelled: boolean): Booking {
    return {
      ...bookingFixture(),
      status: "cancelled",
      paymentStatus: "expired",
      pendingOrder: null,
      cancelledAt: "2026-12-02T18:33:00Z",
      cancellationReason: "trip_cancelled",
      tripCancelled,
    };
  }

  it("reads the operator's cancel and searches other trips when its own trip was cancelled", () => {
    const html = render(tripCancel(true));
    expect(html).toContain(messages.booking.status.cancelledOperator);
    expect(html).toContain(messages.cancellation.cancelled.operatorTitle);
    expect(html).toContain(messages.booking.searchOther);
    expect(html).not.toContain(messages.cancellation.cancelled.withOrderTitle);
  });

  it("reads cancelled with its order and offers its own trip again when another trip was cancelled", () => {
    const html = render(tripCancel(false));
    expect(html).not.toContain(messages.booking.status.cancelledOperator);
    expect(html).not.toContain(messages.cancellation.cancelled.operatorTitle);
    expect(html).toContain(messages.booking.status.cancelled);
    expect(html).toContain(messages.cancellation.cancelled.withOrderTitle);
    expect(html).toContain(messages.cancellation.cancelled.withOrderBody);
    expect(html).toContain(messages.cancellation.cancelled.operatorUnpaidBody);
    expect(hrefsOf(html, "cancelled-order-link")).toEqual(["/orders/o1"]);
    expect(hrefsOf(html, "booking-reselect")).toEqual(["/trips/T1/seats"]);
    expect(html).toContain(messages.booking.pickNewSeats);
    expect(html).not.toContain(messages.booking.searchOther);
  });
});
