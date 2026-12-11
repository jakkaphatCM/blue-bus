import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { TimelineEvent } from "../types";
import { Timeline } from "./timeline";

const wrap = (node: React.ReactNode) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );

const customer = { kind: "person", name: "วิภา สมชายวงศ์", role: "customer" } as const;
const admin = { kind: "person", name: "ปรีชา", role: "admin" } as const;
const system = { kind: "system", name: "", role: "" } as const;
const unknown = { kind: "unknown", name: "", role: "" } as const;

const ev = (
  kind: TimelineEvent["kind"],
  at: string,
  actor: TimelineEvent["actor"],
  data: Record<string, unknown> = {},
): TimelineEvent => ({ kind, at, actor, data });

/** X3's timeline. */
const x3: TimelineEvent[] = [
  ev("created", "2026-12-09T11:40:00Z", customer),
  ev("payment_result", "2026-12-09T11:42:00Z", system, { status: "succeeded", late: false }),
  ev("confirmed", "2026-12-09T11:42:00Z", system, { tickets: 1 }),
  ev("request_created", "2026-12-10T00:05:00Z", customer, {
    reason: "illness_emergency",
    note: "ไม่สบาย เดินทางไม่ได้",
  }),
  ev("request_approved", "2026-12-11T03:31:00Z", admin),
  ev("cancelled", "2026-12-11T03:31:00Z", admin, {
    reason: "admin",
    note: "ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว",
  }),
  ev("refunded", "2026-12-11T03:31:00Z", system, { amount: "540.00" }),
];

/** X3's booking: ฿540.00, its own trip still runs. */
const own = { total: "540.00", tripCancelled: false };

function order(html: string, needles: string[]): number[] {
  return needles.map((n) => html.indexOf(n));
}

describe("Timeline", () => {
  it("renders the events in the API's order, one list item each", () => {
    const html = wrap(<Timeline {...own} events={x3} />);
    const positions = order(html, [
      "สร้างการจอง",
      "ชำระเงินสำเร็จ · ฿540.00",
      "ยืนยันการจอง ออกตั๋ว 1 ใบ",
      "ลูกค้าขอยกเลิก",
      "อนุมัติคำขอยกเลิก",
      "Admin ยกเลิกการจอง",
      "คืนเงิน ฿540.00 (จำลอง)",
    ]);
    expect(positions.every((p) => p >= 0)).toBe(true);
    expect([...positions].sort((a, b) => a - b)).toEqual(positions);
    expect(html.match(/<li/g)).toHaveLength(7);
  });

  it("keeps the API's order even when the times are not ascending", () => {
    const html = wrap(
      <Timeline
        {...own}
        events={[
          ev("expired", "2026-12-11T05:00:00Z", system),
          ev("created", "2026-12-11T01:00:00Z", customer),
        ]}
      />,
    );
    expect(html.indexOf("หมดอายุ")).toBeLessThan(html.indexOf("สร้างการจอง"));
  });

  it("names each actor: a person with their role, the system, or unknown", () => {
    const html = wrap(
      <Timeline
        {...own}
        events={[
          ev("created", "2026-12-09T11:40:00Z", customer),
          ev("checked_in", "2026-12-12T01:00:00Z", {
            kind: "person",
            name: "สมศรี",
            role: "staff",
          }),
          ev("request_approved", "2026-12-11T03:31:00Z", admin),
          ev("confirmed", "2026-12-09T11:42:00Z", system),
          ev("cancelled", "2026-12-11T03:31:00Z", unknown, { reason: "customer" }),
        ]}
      />,
    );
    expect(html).toContain("วิภา สมชายวงศ์ (ลูกค้า)");
    expect(html).toContain("สมศรี (พนักงาน)");
    expect(html).toContain("ปรีชา (Admin)");
    expect(html).toContain("9 ธ.ค. 69 18:42 · ระบบ");
    expect(html).toContain("11 ธ.ค. 69 10:31 · ไม่ทราบ");
  });

  it("shows each kind's details from its data", () => {
    const html = wrap(
      <Timeline
        {...own}
        events={[
          ...x3,
          ev("payment_result", "2026-12-11T02:14:00Z", system, {
            status: "failed",
            failureReason: "card_declined",
            late: false,
            orderTotal: "2600.00",
            others: ["Q4TN8C"],
          }),
          ev(
            "checked_in",
            "2026-12-12T01:00:00Z",
            { kind: "person", name: "สมศรี", role: "staff" },
            {
              seatNo: "7C",
              passengerName: "วิภา สมชายวงศ์",
              method: "qr",
            },
          ),
          ev("request_rejected", "2026-12-11T03:31:00Z", admin, { decisionNote: "เลยกำหนดแล้ว" }),
        ]}
      />,
    );
    expect(html).toContain("ป่วย/เหตุฉุกเฉิน · &quot;ไม่สบาย เดินทางไม่ได้&quot;");
    expect(html).toContain("&quot;ลูกค้าโทรแจ้งป่วย ยืนยันตัวตนแล้ว&quot;");
    expect(html).toContain("ชำระเงินไม่สำเร็จ");
    expect(html).toContain("บัตรถูกปฏิเสธ");
    expect(html).toContain("จ่ายรวมกับ Q4TN8C ยอดรวม ฿2,600.00");
    expect(html).toContain("เช็กอิน วิภา สมชายวงศ์ · ที่นั่ง 7C");
    expect(html).toContain("สแกน QR");
    expect(html).toContain("&quot;เลยกำหนดแล้ว&quot;");
  });

  it("flags a late payment result", () => {
    const html = wrap(
      <Timeline
        {...own}
        events={[
          ev("payment_result", "2026-12-11T02:24:00Z", system, {
            status: "refund_required",
            late: true,
          }),
        ]}
      />,
    );
    expect(html).toContain("ต้องคืนเงิน");
    expect(html).toContain("เงินเข้าหลังหมดเวลาชำระ");
  });

  it("does not crash on missing or mistyped data keys", () => {
    const html = wrap(
      <Timeline
        {...own}
        events={[
          ev("payment_result", "2026-12-11T02:14:00Z", system, { status: 7, others: "x" }),
          ev("confirmed", "2026-12-11T02:15:00Z", system, { tickets: "two" }),
          ev("checked_in", "2026-12-12T01:00:00Z", unknown),
          ev("cancelled", "2026-12-11T03:31:00Z", unknown),
          ev("refunded", "2026-12-11T03:31:00Z", system, { amount: null }),
          ev("request_created", "2026-12-10T00:05:00Z", customer, { reason: "nope" }),
        ]}
      />,
    );
    expect(html).toContain("ผลการชำระเงิน");
    expect(html).toContain("ยืนยันการจอง ออกตั๋ว");
    expect(html).toContain("เช็กอิน");
    expect(html).toContain("ยกเลิกการจอง");
    expect(html).toContain("คืนเงิน (จำลอง)");
    expect(html).toContain("ลูกค้าขอยกเลิก");
    expect(html).not.toContain("undefined");
    expect(html).not.toContain("NaN");
  });

  it("says so when there are no events", () => {
    expect(wrap(<Timeline {...own} events={[]} />)).toContain("ยังไม่มีเหตุการณ์");
  });

  it("adds the booking's own amount to a succeeded payment only (frames D1, X3)", () => {
    const html = wrap(
      <Timeline
        total="1300.00"
        tripCancelled={false}
        events={[
          ev("payment_result", "2026-12-11T02:14:00Z", system, {
            status: "failed",
            failureReason: "card_declined",
          }),
          ev("payment_result", "2026-12-11T02:15:00Z", system, {
            status: "succeeded",
            orderTotal: "2600.00",
            others: ["Q4TN8C"],
          }),
        ]}
      />,
    );
    expect(html).toContain("ชำระเงินสำเร็จ · ฿1,300.00");
    expect(html).toContain("จ่ายรวมกับ Q4TN8C ยอดรวม ฿2,600.00");
    expect(html).not.toContain("ชำระเงินไม่สำเร็จ · ");
  });

  it("names the operator for a trip cancel only when the booking's own trip was cancelled", () => {
    const events = [ev("cancelled", "2026-12-11T03:31:00Z", admin, { reason: "trip_cancelled" })];
    const ownTrip = wrap(<Timeline total="540.00" tripCancelled events={events} />);
    expect(ownTrip).toContain("ยกเลิกเพราะยกเลิกเที่ยวรถ");
    expect(ownTrip).not.toContain("ยกเลิกพร้อมคำสั่งซื้อ");
    const withOrder = wrap(<Timeline total="540.00" tripCancelled={false} events={events} />);
    expect(withOrder).toContain("ยกเลิกพร้อมคำสั่งซื้อ");
    expect(withOrder).not.toContain("ยกเลิกเพราะยกเลิกเที่ยวรถ");
  });
});
