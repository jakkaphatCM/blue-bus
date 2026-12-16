import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { BookingListItem } from "../types";
import { BookingCard } from "./booking-card";
import { BookingsTable } from "./bookings-table";
import { EmptyState } from "./empty-state";

const station = (province: string, nameTh: string) => ({
  id: nameTh,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});

const item: BookingListItem = {
  id: "01JBOOKING0000000000000001",
  reference: "BX7K2M",
  status: "confirmed",
  paymentStatus: "succeeded",
  total: "1300.00",
  createdAt: "2026-12-11T02:12:00Z",
  customer: { name: "สมชาย ใจดี", email: "somchai@example.com" },
  trip: {
    id: "t1",
    departureAt: "2026-12-12T01:30:00Z",
    origin: station("กรุงเทพมหานคร", "หมอชิต 2"),
    destination: station("เชียงใหม่", "บขส. 2"),
  },
  matchedPassenger: null,
  hasPendingRequest: false,
};

const wrap = (node: React.ReactNode) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );

describe("BookingsTable", () => {
  const html = wrap(<BookingsTable items={[item]} />);

  it("shows the reference, the customer, the route with provinces and the Thai dates", () => {
    expect(html).toContain("BX7K2M");
    expect(html).toContain("สมชาย ใจดี");
    expect(html).toContain("somchai@example.com");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (บขส. 2)");
    expect(html).toContain("ส. 12 ธ.ค. 69 · 08:30");
    expect(html).toContain("11 ธ.ค. 69 09:12");
  });

  it("shows the booking and payment badges and the total in baht", () => {
    expect(html).toContain("ยืนยันแล้ว");
    expect(html).toContain("สำเร็จ");
    expect(html).toContain("฿1,300.00");
  });

  it("links the row to the booking page", () => {
    expect(html).toContain('href="/admin/bookings/01JBOOKING0000000000000001"');
  });

  it("names the matched passenger and the pending request only when set", () => {
    expect(html).not.toContain("ผู้โดยสาร:");
    expect(html).not.toContain("มีคำขอยกเลิก");
    const matched = wrap(
      <BookingsTable
        items={[{ ...item, matchedPassenger: "สมชาย สมชายวงศ์", hasPendingRequest: true }]}
      />,
    );
    expect(matched).toContain("ผู้โดยสาร: สมชาย สมชายวงศ์");
    expect(matched).toContain("มีคำขอยกเลิก");
  });
});

describe("BookingsTable long text", () => {
  const email = "requester@e2e-bo.blueb" + "us.local";
  const html = wrap(
    <BookingsTable
      items={[{ ...item, customer: { name: "สมชาย", email }, hasPendingRequest: true }]}
    />,
  );

  it("keeps the email on one line, truncated, with the full address as title", () => {
    expect(html).toMatch(
      new RegExp(
        `<span[^>]*title="${email}"[^>]*class="[^"]*\\btruncate\\b[^"]*"|<span[^>]*class="[^"]*\\btruncate\\b[^"]*"[^>]*title="${email}"`,
      ),
    );
    expect(html).toContain(`>${email}</span>`);
    expect(html).not.toContain("break-all");
  });

  it("never wraps the pending request tag", () => {
    expect(html).toMatch(/data-testid="booking-pending-request"[^>]*whitespace-nowrap/);
  });
});

describe("BookingCard", () => {
  it("shows the reference, status, route, departure, customer, total and payment", () => {
    const html = wrap(<BookingCard item={item} />);
    expect(html).toContain("BX7K2M");
    expect(html).toContain("ยืนยันแล้ว");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (บขส. 2)");
    expect(html).toContain("ส. 12 ธ.ค. 69 · 08:30");
    expect(html).toContain("สมชาย ใจดี");
    expect(html).toContain("฿1,300.00");
    expect(html).toContain("สำเร็จ");
    expect(html).toContain('href="/admin/bookings/01JBOOKING0000000000000001"');
  });

  it("names the matched passenger and the pending request only when set", () => {
    expect(wrap(<BookingCard item={item} />)).not.toContain("ผู้โดยสาร:");
    const html = wrap(
      <BookingCard
        item={{
          ...item,
          status: "expired",
          paymentStatus: "refund_required",
          matchedPassenger: "สมชาย สมชายวงศ์",
          hasPendingRequest: true,
        }}
      />,
    );
    expect(html).toContain("ผู้โดยสาร: สมชาย สมชายวงศ์");
    expect(html).toContain("มีคำขอยกเลิก");
    expect(html).toContain("หมดอายุ");
    expect(html).toContain("ต้องคืนเงิน");
  });
});

describe("EmptyState", () => {
  it("offers to clear when a search or filter is set", () => {
    const html = wrap(<EmptyState filtered />);
    expect(html).toContain("ไม่พบการจองที่ตรงกับตัวกรอง");
    expect(html).toContain("ล้างตัวกรอง");
    expect(html).toContain('href="/admin/bookings"');
  });

  it("says there are no bookings yet when nothing is set", () => {
    const html = wrap(<EmptyState filtered={false} />);
    expect(html).toContain("ยังไม่มีการจอง");
    expect(html).not.toContain("ล้างตัวกรอง");
  });
});
