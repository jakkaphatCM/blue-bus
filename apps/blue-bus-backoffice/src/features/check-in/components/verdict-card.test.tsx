import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { CheckInOutcome, CheckInVerdict } from "../types";
import { trip, verdict } from "../utils/test-check-in";
import { OUTCOME_ICON, VerdictCard } from "./verdict-card";

function render(v: CheckInVerdict, viewerId = "01OTHER", compact = false): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <VerdictCard verdict={v} viewerId={viewerId} compact={compact} />
    </NextIntlClientProvider>,
  );
}

const OUTCOMES = Object.keys(th.checkIn.outcome) as CheckInOutcome[];

describe("VerdictCard", () => {
  it("covers all ten outcomes", () => {
    expect(OUTCOMES).toHaveLength(10);
  });

  it.each(OUTCOMES)("renders the title for %s", (outcome) => {
    const html = render(verdict({ outcome }));
    expect(html).toContain(th.checkIn.outcome[outcome].title);
    expect(html).toContain(`data-outcome="${outcome}"`);
  });

  it.each(OUTCOMES)("renders its own glyph for %s", (outcome) => {
    expect(render(verdict({ outcome }))).toContain(`>${OUTCOME_ICON[outcome]}</span>`);
  });

  it("shows no passenger, seat or booking for invalid_code", () => {
    const html = render(verdict({ outcome: "invalid_code" }));
    expect(html).not.toContain("John Carter");
    expect(html).not.toContain("P4D9TA");
    expect(html).not.toContain("verdict-seat");
  });

  it("shows passenger, seat and a paid booking for a valid ticket", () => {
    const html = render(verdict());
    expect(html).toContain("John Carter");
    expect(html).toContain("1C");
    expect(html).toContain("P4D9TA · ชำระแล้ว");
  });

  it("says คุณ when the viewer checked the ticket in", () => {
    const checkIn = {
      at: "2026-12-06T23:42:00Z",
      staffId: "01ME",
      staffName: "สมพร",
      method: "qr" as const,
    };
    const html = render(verdict({ outcome: "already_checked_in", checkIn }), "01ME");
    expect(html).toContain("เมื่อ 06:42 โดย คุณ (QR)");
    expect(html).not.toContain("สมพร");
  });

  it("names the staff member when someone else checked in", () => {
    const checkIn = {
      at: "2026-12-06T23:42:00Z",
      staffId: "01ME",
      staffName: "สมพร",
      method: "manual" as const,
    };
    expect(render(verdict({ outcome: "already_checked_in", checkIn }))).toContain(
      "โดย สมพร (เลขการจอง)",
    );
  });

  it("names the real trip for wrong_trip", () => {
    const html = render(verdict({ outcome: "wrong_trip", realTrip: trip }));
    expect(html).toContain("08:00");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
  });

  it("shows when check-in opens for too_early", () => {
    expect(render(verdict({ outcome: "too_early", opensAt: "2026-12-06T23:00:00Z" }))).toContain(
      "06:00",
    );
  });

  it("shows the booking as refunded for a refunded cancelled ticket", () => {
    const html = render(verdict({ outcome: "ticket_cancelled", paymentStatus: "refunded" }));
    expect(html).toContain("P4D9TA · คืนเงินแล้ว");
  });

  it("renders no empty paragraph for valid", () => {
    expect(render(verdict())).not.toContain('<p class="mt-2');
  });

  it("compact: one line with the name, the seat and the check-in time, and no list", () => {
    const html = render(
      verdict({
        outcome: "checked_in",
        checkIn: { at: "2026-12-07T00:21:00Z", staffId: "01ME", staffName: "ฉัน", method: "qr" },
      }),
      "01ME",
      true,
    );
    expect(html).toContain("John Carter · ที่นั่ง 1C · 07:21");
    expect(html).toContain('data-tone="ok"');
    expect(html).not.toContain("<dl");
  });

  it("compact: leaves the time out when there is no check-in", () => {
    const html = render(verdict({ outcome: "checked_in" }), "01ME", true);
    expect(html).toContain("John Carter · ที่นั่ง 1C<");
  });

  it("a non-compact verdict is a white card with a tone border and a filled icon", () => {
    const html = render(verdict());
    expect(html).toContain("bg-surface");
    expect(html).not.toContain("bg-success-subtle");
    expect(html).toContain("border-verdict-ok");
    expect(html).toContain("bg-verdict-ok");
    expect(html).toContain("text-white");
    expect(html).not.toContain("border-current");
    expect(render(verdict({ outcome: "ticket_cancelled" }))).toContain("bg-verdict-danger");
  });

  it("only the compact ok card turns green", () => {
    const done = render(verdict({ outcome: "checked_in" }), "01ME", true);
    expect(done).toContain("bg-success-subtle");
    expect(done).not.toContain("bg-surface ");
    expect(render(verdict({ outcome: "too_early" }), "01ME", true)).toContain("bg-surface");
  });
});
