import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { CheckInVerdict, LookupResult } from "../types";
import { verdict } from "../utils/test-check-in";
import { bookingTicketIds, LookupView, type LookupViewProps } from "./lookup-dialog";

function lookupResult(tickets: CheckInVerdict[], over: Partial<LookupResult> = {}): LookupResult {
  return {
    bookingId: "01BOOKING3",
    bookingReference: "R2XH8M",
    bookingStatus: "confirmed",
    paymentStatus: "paid",
    outcome: null,
    tickets,
    ...over,
  };
}

const THREE = [
  verdict({ ticketId: "T2A", seatNo: "2A", passengerName: "A" }),
  verdict({ ticketId: "T2B", seatNo: "2B", passengerName: "B" }),
  verdict({ ticketId: "T2C", seatNo: "2C", passengerName: "C" }),
];

function render(over: Partial<LookupViewProps> = {}): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <LookupView
        reference="R2XH8M"
        result={lookupResult(THREE)}
        loading={false}
        errorCode={null}
        checkInResults={null}
        busy={false}
        canCheckIn
        viewerId="01ME"
        onCheckIn={() => undefined}
        onClose={() => undefined}
        {...over}
      />
    </NextIntlClientProvider>,
  );
}

describe("LookupView", () => {
  it("shows the heading, the seat count and a check-in button per valid ticket", () => {
    const html = render();
    expect(html).toContain("การจอง R2XH8M");
    expect(html).toContain("3 ที่นั่งในเที่ยวนี้ · ชำระแล้ว");
    expect(html.match(/data-testid="lookup-check-in"/g)).toHaveLength(3);
    expect(html).toContain("เช็กอินทั้งหมด (3)");
  });

  it.each([
    ["succeeded", "ชำระแล้ว"],
    ["pending", "รอชำระ"],
    ["failed", "ชำระไม่สำเร็จ"],
    ["expired", "หมดเวลาชำระ"],
    ["refund_required", "รอคืนเงิน"],
    ["refunded", "คืนเงินแล้ว"],
  ])("translates the %s payment status", (status, text) => {
    const html = render({ result: lookupResult(THREE, { paymentStatus: status }) });
    expect(html).toContain(`3 ที่นั่งในเที่ยวนี้ · ${text}`);
    expect(html).not.toContain(status);
  });

  it("closes with ปิด before a check-in and with a single เสร็จ after it", () => {
    const before = render();
    expect(before).toMatch(/data-testid="lookup-done"[^>]*>ปิด</);
    expect(before).toContain("lookup-check-in-all");
    const after = render({ checkInResults: [verdict({ outcome: "checked_in", seatNo: "2A" })] });
    expect(after).toMatch(/data-testid="lookup-done"[^>]*>เสร็จ</);
    expect(after).not.toContain("lookup-check-in-all");
  });

  it("titles a pending lookup with the reference", () => {
    expect(render({ result: null, loading: true })).toContain("ค้นเลขการจอง R2XH8M");
  });

  it("sends every ticket of the booking for the whole-booking check-in", () => {
    const result = lookupResult([
      verdict({ ticketId: "T2A", seatNo: "2A", outcome: "already_checked_in" }),
      verdict({ ticketId: "T2B", seatNo: "2B" }),
      verdict({ ticketId: "T2C", seatNo: "2C" }),
    ]);
    expect(bookingTicketIds(result)).toEqual(["T2A", "T2B", "T2C"]);
  });

  it("reads the done and skipped seats in the summary note", () => {
    const html = render({
      checkInResults: [
        verdict({ seatNo: "2A", outcome: "already_checked_in" }),
        verdict({ seatNo: "2B", outcome: "checked_in" }),
        verdict({ seatNo: "2C", outcome: "checked_in" }),
      ],
    });
    expect(html).toContain("เช็กอินแล้ว 2 คน (2B, 2C) · ข้าม 1 คนที่เช็กอินไปก่อนแล้ว (2A)");
  });

  it("shows the departed title and no success note for a refused check-in", () => {
    const html = render({ checkInResults: [verdict({ outcome: "departed", seatNo: "1C" })] });
    expect(html).toContain("รถออกแล้ว");
    expect(html).toContain('data-testid="lookup-refused-note"');
    expect(html).not.toContain("lookup-summary-note");
  });

  it("shows the not-found note and hint for BOOKING_NOT_FOUND", () => {
    const html = render({ reference: "ZZ12AB", result: null, errorCode: "BOOKING_NOT_FOUND" });
    expect(html).toMatch(/<h2[^>]*>ค้นเลขการจอง<\/h2>/);
    expect(html).toMatch(
      /<input[^>]*value="ZZ12AB"[^>]*readOnly=""|<input[^>]*readOnly=""[^>]*value="ZZ12AB"/,
    );
    expect(html).toContain("ไม่พบการจองนี้ในเที่ยวนี้ ตรวจเลขอีกครั้ง");
    expect(html).toContain("สแกน QR บนตั๋ว");
  });

  it("lists the tickets as one divided list with outline per-ticket buttons", () => {
    const html = render();
    expect(html).toMatch(/<ul class="[^"]*divide-y[^"]*" data-testid="lookup-tickets"/);
    const button = /<button[^>]*data-testid="lookup-check-in"[^>]*>/.exec(html)?.[0] ?? "";
    expect(button).toContain("border-line-strong");
    expect(button).not.toContain("bg-brand");
  });

  it("puts ปิด before the whole-booking check-in in the right-aligned footer", () => {
    const html = render();
    expect(html.indexOf('data-testid="lookup-done"')).toBeLessThan(
      html.indexOf('data-testid="lookup-check-in-all"'),
    );
  });

  it("shows the generic not-found text for TRIP_NOT_FOUND", () => {
    const html = render({ result: null, errorCode: "TRIP_NOT_FOUND" });
    expect(html).toContain("ไม่พบเที่ยวรถนี้");
  });

  it("shows only the verdict card for a not_paid booking", () => {
    const html = render({
      result: lookupResult([], { outcome: "not_paid", paymentStatus: "pending" }),
    });
    expect(html).toContain("ยังไม่ชำระเงิน");
    expect(html).not.toContain("lookup-tickets");
    expect(html).not.toContain("lookup-check-in");
  });

  it("has no check-in buttons when canCheckIn is false", () => {
    const html = render({ canCheckIn: false });
    expect(html).not.toContain("lookup-check-in");
    expect(html).toContain("lookup-done");
  });

  it("disables the buttons while busy", () => {
    const html = render({ busy: true });
    for (const id of ["lookup-check-in-all", "lookup-done"]) {
      expect(new RegExp(`<button[^>]*data-testid="${id}"[^>]*disabled`).test(html)).toBe(true);
    }
  });
});
