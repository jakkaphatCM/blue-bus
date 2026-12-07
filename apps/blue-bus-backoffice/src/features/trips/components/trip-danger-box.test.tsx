import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { TripOpsView } from "../types";
import { tripView } from "../utils/test-trip";
import { TripDangerBox } from "./trip-danger-box";

function render(trip: TripOpsView): string {
  const noop = () => undefined;
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <TripDangerBox trip={trip} onCancel={noop} onDelete={noop} />
    </NextIntlClientProvider>,
  );
}

describe("TripDangerBox", () => {
  it("offers only ยกเลิกเที่ยว for a trip that cannot be deleted", () => {
    const html = render(tripView({ deleteBlock: "generated" }));
    expect(html).toContain("ส่วนอันตราย");
    expect(html).toContain('data-testid="trip-cancel-open"');
    expect(html).not.toContain('data-testid="trip-delete-open"');
  });

  it("offers ลบเที่ยว first, then ยกเลิกเที่ยว, for a deletable one-off trip", () => {
    const html = render(tripView({ scheduleId: null, source: "manual", deleteBlock: null }));
    expect(html).toContain(">ลบเที่ยว</button>");
    expect(html).toContain(">ยกเลิกเที่ยว</button>");
    expect(html.indexOf("trip-delete-open")).toBeLessThan(html.indexOf("trip-cancel-open"));
    expect(html).toContain("ยังไม่เคยมีการจอง");
  });

  it("explains cancel as the bus never leaving when the trip is overdue", () => {
    const html = render(tripView({ overdue: true }));
    expect(html).toContain("ใช้เมื่อรถไม่ได้ออกจริง");
  });

  it("offers no cancel when the trip is not cancellable", () => {
    const html = render(tripView({ cancellable: false, scheduleId: null, deleteBlock: null }));
    expect(html).not.toContain('data-testid="trip-cancel-open"');
    expect(html).toContain('data-testid="trip-delete-open"');
  });

  it("renders nothing once the trip has departed, completed or been cancelled", () => {
    for (const status of ["departed", "completed", "cancelled"] as const) {
      expect(render(tripView({ status, cancellable: false, deleteBlock: null }))).toBe("");
    }
  });
});
