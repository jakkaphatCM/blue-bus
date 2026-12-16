import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { PickerTrip } from "../types";
import { TripPickerRow } from "./trip-picker-row";

// Testing Library and a DOM environment are not installed in this app, so the
// row is rendered to static markup and read as a detached document.
function trip(over: Partial<PickerTrip> = {}): PickerTrip {
  return {
    id: "t1",
    departureAt: "2026-12-07T02:30:00Z",
    arrivalAt: "2026-12-07T09:00:00Z",
    status: "scheduled",
    origin: {
      id: "s1",
      nameTh: "บขส. 3",
      nameEn: null,
      province: "ขอนแก่น",
      provinceEn: null,
      address: "ถนนทดสอบ",
    },
    destination: {
      id: "s2",
      nameTh: "หมอชิต 2",
      nameEn: null,
      province: "กรุงเทพมหานคร",
      provinceEn: null,
      address: "ถนนทดสอบ",
    },
    busPlate: "40-1122",
    assignable: true,
    notAssignableReason: null,
    assigned: false,
    coveredByHomeStation: false,
    ...over,
  };
}

function render(t: PickerTrip, pending = false): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <ul>
        <TripPickerRow trip={t} locale="th" pending={pending} onAssign={() => undefined} />
      </ul>
    </NextIntlClientProvider>,
  );
}

function buttonTag(html: string): string | undefined {
  return /<button[^>]*>/.exec(html)?.[0];
}

describe("TripPickerRow", () => {
  it("shows the time, route and bus of the trip", () => {
    const html = render(trip());
    expect(html).toContain("09:30");
    expect(html).toContain("16:00");
    expect(html).toContain("ขอนแก่น (บขส. 3) → กรุงเทพมหานคร (หมอชิต 2)");
    expect(html).toContain("รถ 40-1122");
  });

  it("offers an enabled assign button for an assignable trip", () => {
    const html = render(trip());
    const button = buttonTag(html);
    expect(html).toContain('data-state="assign"');
    expect(button).toBeDefined();
    expect(button).not.toContain('disabled=""');
    expect(button).toContain('aria-label="มอบหมาย 09:30 ขอนแก่น (บขส. 3) → กรุงเทพมหานคร (หมอชิต 2)"');
  });

  it("disables the assign button and marks it busy while its call is pending", () => {
    const button = buttonTag(render(trip(), true));
    expect(button).toContain('disabled=""');
    expect(button).toContain('aria-busy="true"');
  });

  it("shows assigned without a button, even when a home station also covers it", () => {
    const html = render(trip({ assigned: true, coveredByHomeStation: true }));
    expect(html).toContain('data-state="assigned"');
    expect(html).toContain("✓ มอบหมายแล้ว");
    expect(buttonTag(html)).toBeUndefined();
  });

  it("shows covered by a home station without a button", () => {
    const html = render(trip({ coveredByHomeStation: true }));
    expect(html).toContain('data-state="covered"');
    expect(html).toContain("ครอบคลุมโดยสถานีประจำ");
    expect(buttonTag(html)).toBeUndefined();
  });

  it("names why an unavailable trip cannot be assigned", () => {
    const cancelled = render(
      trip({ status: "cancelled", assignable: false, notAssignableReason: "cancelled" }),
    );
    expect(cancelled).toContain('data-state="unavailable"');
    expect(cancelled).toContain("ยกเลิกแล้ว มอบหมายไม่ได้");
    expect(buttonTag(cancelled)).toBeUndefined();
    expect(render(trip({ assignable: false, notAssignableReason: "past" }))).toContain(
      "ผ่านไปแล้ว มอบหมายไม่ได้",
    );
    expect(render(trip({ assignable: false, notAssignableReason: "completed" }))).toContain(
      "เสร็จสิ้นแล้ว มอบหมายไม่ได้",
    );
  });
});
