import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { BookingDetail, CancellationRequestView } from "../types";
import { bookingDetail } from "../utils/test-booking";
import { CancellationCard } from "./cancellation-card";

const wrap = (booking: BookingDetail) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <CancellationCard booking={booking} />
    </NextIntlClientProvider>,
  );

const blocked = (
  reason: NonNullable<BookingDetail["adminCancel"]["reason"]>,
  over: Partial<BookingDetail> = {},
) => bookingDetail({ adminCancel: { allowed: false, reason }, ...over });

const request: CancellationRequestView = {
  id: "req1",
  status: "pending",
  reason: "illness_emergency",
  note: "ไม่สบาย",
  createdAt: "2026-12-10T00:05:00Z",
  decidedAt: null,
  decisionNote: null,
};

describe("CancellationCard", () => {
  it("not_confirmed while pending: the order expires by itself at its deadline (X2)", () => {
    const html = wrap(
      blocked("not_confirmed", {
        status: "pending_payment",
        paymentStatus: "pending",
        confirmedAt: null,
        tickets: [],
      }),
    );
    expect(html).toContain("ยังไม่ชำระเงิน คำสั่งซื้อจะหมดอายุเองเวลา 09:22");
  });

  it("not_confirmed once expired: nothing is left to cancel", () => {
    const html = wrap(blocked("not_confirmed", { status: "expired", tickets: [] }));
    expect(html).toContain("การจองหมดอายุแล้วเมื่อ 11 ธ.ค. 69 09:22 ไม่มีอะไรต้องยกเลิก");
  });

  it("trip_cancelled: points to re-running the trip cancel, with a link to the trip page", () => {
    const html = wrap(blocked("trip_cancelled", { tripStatus: "cancelled" }));
    expect(html).toContain(
      "ยกเลิกไม่ได้: เที่ยวรถถูกยกเลิกแล้ว — ยกเลิกเที่ยวรถซ้ำในหน้าเที่ยวรถเพื่อจัดการการจองที่ค้าง",
    );
    expect(html).toContain('href="/admin/trips/trip1"');
  });

  it("departed (X2)", () => {
    const html = wrap(blocked("departed", { tripStatus: "departed" }));
    expect(html).toContain("ยกเลิกไม่ได้: เที่ยวรถออกเดินทางแล้ว");
  });

  it("checked_in counts the passengers who checked in (X2)", () => {
    const booking = bookingDetail();
    const html = wrap(
      blocked("checked_in", {
        tickets: booking.tickets.map((tk, i) =>
          i === 0 ? { ...tk, status: "used", checkedInAt: "2026-12-12T01:00:00Z" } : tk,
        ),
      }),
    );
    expect(html).toContain("ยกเลิกไม่ได้: ผู้โดยสารเช็กอินแล้ว 1 คน");
  });

  it("shows a pending request with a link to its review page (X2)", () => {
    const html = wrap(
      bookingDetail({ cancellation: { ...bookingDetail().cancellation, request } }),
    );
    expect(html).toContain("รอพิจารณา");
    expect(html).toContain("ป่วย/เหตุฉุกเฉิน");
    expect(html).toContain('href="/admin/cancellations/req1"');
    expect(html).toContain("ไปที่คำขอยกเลิก");
  });

  it("shows the customer's request deadline when nothing is going on (D1)", () => {
    const html = wrap(bookingDetail({ serverTime: "2026-12-11T01:00:00Z" }));
    expect(html).toContain("ไม่มีคำขอยกเลิก · ลูกค้าขอได้ถึง 11 ธ.ค. 69 08:30");
    expect(html).not.toContain('data-testid="cancellation-blocked"');
  });

  it("says the customer can no longer ask once the request deadline passed", () => {
    const html = wrap(bookingDetail({ serverTime: "2026-12-11T01:30:00Z" }));
    expect(html).toContain("ไม่มีคำขอยกเลิก · หมดเวลาที่ลูกค้าจะขอแล้ว (11 ธ.ค. 69 08:30)");
  });

  it("after an Admin cancel: who, when, the note and the refund (X3)", () => {
    const html = wrap(
      bookingDetail({
        status: "cancelled",
        paymentStatus: "refunded",
        cancelledAt: "2026-12-11T03:31:00Z",
        cancellationReason: "admin",
        cancelledBy: { kind: "person", name: "ปรีชา", role: "admin" },
        cancellationNote: "ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว",
        refund: { amount: "540.00", refundedAt: "2026-12-11T03:31:00Z" },
        adminCancel: { allowed: false, reason: "not_confirmed" },
      }),
    );
    expect(html).toContain("ปรีชา (Admin)");
    expect(html).toContain("11 ธ.ค. 69 10:31");
    expect(html).toContain("ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว");
    expect(html).toContain("฿540.00 (จำลอง)");
    expect(html).not.toContain("ยกเลิกไม่ได้");
  });

  it("names the reason when another path cancelled the booking", () => {
    const html = wrap(
      bookingDetail({
        status: "cancelled",
        cancelledAt: "2026-12-11T03:31:00Z",
        cancellationReason: "trip_cancelled",
        tripCancelled: true,
        cancelledBy: { kind: "unknown", name: "", role: "" },
        adminCancel: { allowed: false, reason: "not_confirmed" },
      }),
    );
    expect(html).toContain("ยกเลิกเพราะยกเลิกเที่ยวรถ");
    expect(html).toContain("ไม่ทราบ");
  });

  it("says cancelled with its order when only another booking's trip was cancelled", () => {
    const html = wrap(
      bookingDetail({
        status: "cancelled",
        cancelledAt: "2026-12-11T03:31:00Z",
        cancellationReason: "trip_cancelled",
        tripCancelled: false,
        adminCancel: { allowed: false, reason: "not_confirmed" },
      }),
    );
    expect(html).toContain("ยกเลิกพร้อมคำสั่งซื้อ");
    expect(html).not.toContain("ยกเลิกเพราะยกเลิกเที่ยวรถ");
  });

  it("after an Admin cancel that approved a pending request: only X3's rows, no request block", () => {
    const html = wrap(
      bookingDetail({
        status: "cancelled",
        cancelledAt: "2026-12-11T03:31:00Z",
        cancellationReason: "admin",
        cancelledBy: { kind: "person", name: "ปรีชา", role: "admin" },
        cancellationNote: "ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว",
        refund: { amount: "540.00", refundedAt: "2026-12-11T03:31:00Z" },
        adminCancel: { allowed: false, reason: "not_confirmed" },
        cancellation: {
          ...bookingDetail().cancellation,
          request: { ...request, status: "approved", decidedAt: "2026-12-11T03:31:00Z" },
        },
      }),
    );
    expect(html.split(">เหตุผล<")).toHaveLength(2);
    expect(html).not.toContain("ไปที่คำขอยกเลิก");
    expect(html).not.toContain("อนุมัติแล้ว");
    expect(html).toContain("ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว");
    expect(html).toContain("฿540.00 (จำลอง)");
  });
});
