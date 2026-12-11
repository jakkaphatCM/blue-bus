import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { BookingStatusBadge, isMutedStatus, PaymentStatusBadge } from "./status-badge";

const wrap = (node: React.ReactNode) =>
  renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );

describe("BookingStatusBadge", () => {
  it("labels and tones each known status", () => {
    expect(wrap(<BookingStatusBadge status="confirmed" />)).toMatch(
      /class="[^"]*bg-success-subtle[^"]*">ยืนยันแล้ว</,
    );
    expect(wrap(<BookingStatusBadge status="travelled" />)).toMatch(
      /class="[^"]*bg-brand-subtle[^"]*">เดินทางแล้ว</,
    );
  });

  it("shows an unknown or stored-only value in a neutral badge instead of breaking", () => {
    const html = wrap(<BookingStatusBadge status="completed" />);
    expect(html).toMatch(/class="[^"]*bg-page text-muted[^"]*">ไม่ทราบสถานะ \(completed\)</);
    // A key of Object.prototype is not a status either.
    expect(wrap(<BookingStatusBadge status="toString" />)).toContain("ไม่ทราบสถานะ (toString)");
  });
});

describe("PaymentStatusBadge", () => {
  it("labels a known status, short and long", () => {
    expect(wrap(<PaymentStatusBadge status="succeeded" />)).toContain("สำเร็จ");
    expect(wrap(<PaymentStatusBadge status="succeeded" long />)).toContain("ชำระเงินสำเร็จ");
  });

  it("shows an unknown value in a neutral badge, short and long", () => {
    for (const long of [false, true]) {
      expect(wrap(<PaymentStatusBadge status="chargeback" long={long} />)).toMatch(
        /class="[^"]*bg-page text-muted[^"]*">ไม่ทราบสถานะ \(chargeback\)</,
      );
    }
  });
});

describe("isMutedStatus", () => {
  it("mutes cancelled and expired only", () => {
    expect(isMutedStatus("cancelled")).toBe(true);
    expect(isMutedStatus("expired")).toBe(true);
    expect(isMutedStatus("travelled")).toBe(false);
    expect(isMutedStatus("completed")).toBe(false);
  });
});
