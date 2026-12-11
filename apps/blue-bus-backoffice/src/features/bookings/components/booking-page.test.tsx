import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { bookingKeys } from "../api/keys";
import type { BookingDetail } from "../types";
import { bookingDetail } from "../utils/test-booking";
import { BookingPage } from "./booking-page";

function render(booking: BookingDetail): string {
  const client = new QueryClient();
  client.setQueryData(bookingKeys.detail(booking.id), booking);
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <BookingPage bookingId={booking.id} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("BookingPage", () => {
  const html = render(bookingDetail());

  it("shows the header: back link, reference and both badges (D1)", () => {
    expect(html).toContain('href="/admin/bookings"');
    expect(html).toContain("รหัสการจอง");
    expect(html).toContain("BX7K2M");
    expect(html).toContain("ยืนยันแล้ว");
    expect(html).toContain("ชำระเงินสำเร็จ");
  });

  it("offers the PDF and the cancel button when tickets exist and the cancel is allowed", () => {
    expect(html).toContain('data-testid="booking-pdf"');
    expect(html).toContain("ดาวน์โหลดตั๋ว PDF");
    expect(html).toContain('data-testid="booking-cancel"');
  });

  it("enables the cancel button: the page opens the X1 dialog from it", () => {
    expect(html).toMatch(/<button[^>]*data-testid="booking-cancel"[^>]*>/);
    expect(html).not.toMatch(/<button[^>]*data-testid="booking-cancel"[^>]*disabled=""/);
    // Closed until pressed.
    expect(html).not.toContain('data-testid="cancel-booking-dialog"');
  });

  it("hides the PDF without tickets and the cancel button when it is not allowed", () => {
    const other = render(
      bookingDetail({ tickets: [], adminCancel: { allowed: false, reason: "departed" } }),
    );
    expect(other).not.toContain('data-testid="booking-pdf"');
    expect(other).not.toContain('data-testid="booking-cancel"');
    expect(other).toContain("ยกเลิกไม่ได้: เที่ยวรถออกเดินทางแล้ว");
  });

  it("shows the trip card with its link, bus and trip status", () => {
    expect(html).toContain('href="/admin/trips/trip1"');
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (บขส. 2)");
    expect(html).toContain("ส. 12 ธ.ค. 69 · 08:30");
    expect(html).toContain("ส. 12 ธ.ค. 69 · 17:30");
    expect(html).toContain("VIP 24 ที่นั่ง · 11-1104 กรุงเทพมหานคร");
    expect(html).toContain("ตามกำหนด");
  });

  it("lists passengers with only the last 4 of the ID, their seat and ticket state", () => {
    expect(html).toContain("ผู้โดยสารและตั๋ว");
    expect(html).toContain("2 คน");
    expect(html).toContain("บัตรประชาชน ···· 4821");
    expect(html).toContain("3A");
    expect(html).toContain("ตั๋วใช้ได้");
  });

  it("shows a check-in time on a used ticket", () => {
    const booking = bookingDetail();
    const used = render({
      ...booking,
      tickets: booking.tickets.map((tk, i) =>
        i === 0 ? { ...tk, status: "used", checkedInAt: "2026-12-12T01:05:00Z" } : tk,
      ),
    });
    expect(used).toContain("เช็กอิน 12 ธ.ค. 69 08:05");
  });

  it("shows the customer with the account and the booking contact", () => {
    expect(html).toContain("ลูกค้า");
    expect(html).toContain("somchai@example.com");
    expect(html).toContain("081-234-5678");
  });

  it("strikes the reference of a cancelled booking", () => {
    const cancelled = render(
      bookingDetail({
        status: "cancelled",
        cancelledAt: "2026-12-11T03:31:00Z",
        cancellationReason: "admin",
        adminCancel: { allowed: false, reason: "not_confirmed" },
      }),
    );
    expect(cancelled).toContain("line-through");
  });

  it("shows a confirmed booking as travelled once its trip arrived (server time), like the list", () => {
    const arrived = render(bookingDetail({ serverTime: "2026-12-12T10:30:00Z" }));
    expect(arrived).toMatch(/data-testid="booking-status"[^>]*>เดินทางแล้ว</);
    expect(html).toMatch(/data-testid="booking-status"[^>]*>ยืนยันแล้ว</);
  });

  it("keeps the header when the API sends a status this build does not know", () => {
    const odd = render({ ...bookingDetail(), status: "completed" as BookingDetail["status"] });
    expect(odd).toContain("BX7K2M");
    expect(odd).toMatch(/data-testid="booking-status"[^>]*>ไม่ทราบสถานะ \(completed\)</);
  });
});
