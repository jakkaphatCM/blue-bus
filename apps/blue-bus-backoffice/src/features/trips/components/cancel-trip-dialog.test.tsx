import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { CancelPreview } from "../types";
import { tripView } from "../utils/test-trip";
import { CancelTripView } from "./cancel-trip-dialog";

const PREVIEW: CancelPreview = {
  paid: 20,
  pending: 0,
  liveHolds: 0,
  pendingRequests: 0,
  roundTrips: 0,
  emails: 20,
  overdue: false,
};
// 1 hour after the mockup trip's 08:00 Bangkok departure.
const NOW = Date.parse("2026-12-07T02:00:00Z");

function render(preview: CancelPreview | null, over: { previewFailed?: boolean } = {}): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <CancelTripView
        trip={tripView()}
        preview={preview}
        previewFailed={over.previewFailed ?? false}
        now={NOW}
        busy={false}
        errorCode={null}
        onConfirm={() => undefined}
        onClose={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

describe("CancelTripView", () => {
  it("lists only the lines with a count above zero", () => {
    const html = render(PREVIEW);
    expect(html).toContain('data-testid="cancel-trip-line-paid"');
    expect(html).toContain("การจองที่จ่ายแล้ว 20 รายการ");
    expect(html).toContain('data-testid="cancel-trip-line-emails"');
    expect(html).toContain("ส่งอีเมลแจ้งลูกค้า 20 คน");
    for (const key of ["pending", "liveHolds", "pendingRequests", "roundTrips"]) {
      expect(html).not.toContain(`cancel-trip-line-${key}`);
    }
  });

  it("says so when nothing is affected", () => {
    const html = render({ ...PREVIEW, paid: 0, emails: 0 });
    expect(html).toContain('data-testid="cancel-trip-none"');
    expect(html).not.toContain("cancel-trip-lines");
  });

  it("shows the red overdue warning only when the preview says overdue", () => {
    expect(render(PREVIEW)).not.toContain("cancel-trip-overdue");
    const html = render({ ...PREVIEW, overdue: true });
    expect(html).toContain('data-testid="cancel-trip-overdue"');
    expect(html).toContain("เลยเวลาออกมาแล้ว 1 ชม.");
  });

  it("labels the confirm button ยกเลิกเที่ยว and holds it until the preview loads", () => {
    const loaded = render(PREVIEW);
    expect(/<button[^>]*data-testid="cancel-trip-confirm"[^>]*>/.exec(loaded)?.[0]).not.toContain(
      'disabled=""',
    );
    expect(loaded).toContain("ยกเลิกเที่ยว</button>");
    const loading = render(null);
    expect(/<button[^>]*data-testid="cancel-trip-confirm"[^>]*>/.exec(loading)?.[0]).toContain(
      'disabled=""',
    );
  });

  it("shows an error instead of the lines when the preview failed", () => {
    const html = render(null, { previewFailed: true });
    expect(html).toContain('data-testid="cancel-trip-preview-error"');
    expect(html).not.toContain("cancel-trip-lines");
  });
});
