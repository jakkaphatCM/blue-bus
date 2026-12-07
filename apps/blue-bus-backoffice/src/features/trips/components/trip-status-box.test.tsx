import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { TripOpsView } from "../types";
import { tripView } from "../utils/test-trip";
import { TripStatusBox } from "./trip-status-box";

/** The opening tag of the step button, or "" when there is none. */
const stepTag = (html: string) => /<button[^>]*data-testid="trip-step"[^>]*>/.exec(html)?.[0] ?? "";

function render(trip: TripOpsView, errorCode: string | null = null): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <TripStatusBox trip={trip} busy={false} errorCode={errorCode} onStep={() => undefined} />
    </NextIntlClientProvider>,
  );
}

describe("TripStatusBox", () => {
  it("shows a disabled ออกแล้ว with the time it opens while outside the depart window", () => {
    const html = render(tripView({ allowedSteps: [] }));
    expect(html).toContain("ตามกำหนด");
    expect(stepTag(html)).toContain('disabled=""');
    expect(html).toContain(">ออกแล้ว</button>");
    expect(html).toContain("กดได้ตั้งแต่ 07:55");
    expect(html).not.toContain("trip-undo");
  });

  it("enables ออกแล้ว inside the depart window, without the hint", () => {
    const html = render(tripView({ allowedSteps: ["departed"] }));
    expect(stepTag(html)).not.toBe("");
    expect(stepTag(html)).not.toContain('disabled=""');
    expect(html).toContain(">ออกแล้ว</button>");
    expect(html).not.toContain("กดได้ตั้งแต่");
  });

  it("offers ถึงแล้ว and an undo link back to ตามกำหนด when departed", () => {
    const html = render(tripView({ status: "departed", allowedSteps: ["completed", "scheduled"] }));
    expect(html).toContain(">ถึงแล้ว</button>");
    expect(html).toContain('data-testid="trip-undo"');
    expect(html).toContain("ย้อนเป็นตามกำหนด");
  });

  it("offers only the undo to ออกแล้ว when completed", () => {
    const html = render(tripView({ status: "completed", allowedSteps: ["departed"] }));
    expect(html).toContain("เสร็จสิ้น");
    expect(html).not.toContain('data-testid="trip-step"');
    expect(html).toContain("ย้อนเป็นออกแล้ว");
  });

  it("has no actions when cancelled", () => {
    const html = render(tripView({ status: "cancelled", allowedSteps: [] }));
    expect(html).toContain("ยกเลิกแล้ว");
    expect(html).not.toContain("<button");
  });

  it("shows a failed step's translated message", () => {
    const html = render(tripView({ allowedSteps: ["departed"] }), "TRIP_STATUS_INVALID");
    expect(html).toContain(th.errors.TRIP_STATUS_INVALID);
  });
});
