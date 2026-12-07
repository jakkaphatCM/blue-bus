import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { CheckInHistoryItem } from "../types";
import { HistoryList } from "./history-list";

const item = (over: Partial<CheckInHistoryItem> = {}): CheckInHistoryItem => ({
  ticketId: "01T1",
  passengerName: "สมชาย ใจดี",
  seatNo: "1A",
  bookingReference: "K7M2QX",
  staffId: "01STAFF",
  staffName: "สมพร",
  method: "qr",
  at: "2026-12-06T23:42:00Z",
  bookingCancelled: false,
  ...over,
});

function render(items: CheckInHistoryItem[], viewerId = "01OTHER"): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <HistoryList items={items} viewerId={viewerId} />
    </NextIntlClientProvider>,
  );
}

describe("HistoryList", () => {
  it("shows คุณ for the viewer and the method label", () => {
    const html = render(
      [item(), item({ ticketId: "01T2", staffId: "01ME", method: "manual" })],
      "01ME",
    );
    expect(html).toContain("คุณ");
    expect(html).toContain("สมพร");
    expect(html).toContain("QR");
    expect(html).toContain("เลขการจอง");
  });

  it("keeps the order it was given", () => {
    const html = render([
      item({ ticketId: "01T2", seatNo: "9D", at: "2026-12-07T00:10:00Z" }),
      item({ ticketId: "01T1", seatNo: "1A" }),
    ]);
    expect(html.indexOf(">9D<")).toBeLessThan(html.indexOf(">1A<"));
  });

  it("shows the table's time in normal weight and the seat as plain text", () => {
    const html = render([item({ seatNo: "2A" })]);
    expect(html).toMatch(
      /<tr[^>]*data-testid="history-row"[^>]*><td class="[^"]*">\d\d:\d\d<\/td><td class="[^"]*">2A<\/td>/,
    );
    expect(html).not.toMatch(/<td class="[^"]*font-semibold[^"]*">\d\d:\d\d</);
  });

  it("flags a booking cancelled later", () => {
    expect(render([item({ bookingCancelled: true })])).toContain("booking-cancelled-later");
  });

  it("says so when empty", () => {
    expect(render([])).toContain("ยังไม่มีการเช็กอิน");
  });
});
