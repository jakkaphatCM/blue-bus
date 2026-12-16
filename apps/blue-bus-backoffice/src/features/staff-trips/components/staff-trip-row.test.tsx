import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffTripView } from "../types";
import { staffTrip } from "../utils/test-staff-trip";
import { StaffTripList } from "./staff-trip-list";
import { StaffTripRow } from "./staff-trip-row";

function render(trip: StaffTripView, canStep = true, layout: "card" | "row" = "card"): string {
  const row = (
    <StaffTripRow
      trip={trip}
      layout={layout}
      busy={false}
      canStep={canStep}
      onStep={() => undefined}
    />
  );
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      {layout === "row" ? (
        <table>
          <tbody>{row}</tbody>
        </table>
      ) : (
        row
      )}
    </NextIntlClientProvider>,
  );
}

const stepTag = (html: string) =>
  /<button[^>]*data-testid="staff-trip-step"[^>]*>/.exec(html)?.[0] ?? "";
const stepText = (html: string) =>
  (/<button[^>]*data-testid="staff-trip-step"[^>]*>([\s\S]*?)<\/button>/.exec(html)?.[1] ?? "")
    .replace(/<span class="sr-only">[\s\S]*?<\/span>/g, "")
    .replace(/<[^>]+>/g, "");
const rootTag = (html: string) => /<(li|tr)[^>]*>/.exec(html)?.[0] ?? "";
const cardLink = (html: string) =>
  /<a[^>]*data-testid="staff-trip-card-link"[^>]*>([\s\S]*?)<\/a>/.exec(html);

// The fixture leaves at 08:00 Bangkok (01:00Z); check-in opens at 06:00 (23:00Z the day before)
// and "ออกแล้ว" may be pressed from 07:55.
const BEFORE_WINDOW = new Date("2026-12-06T22:00:00Z");
const WINDOW_OPEN = new Date("2026-12-06T23:30:00Z");

describe("StaffTripRow card, check-in window open", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(WINDOW_OPEN);
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("highlights the card and offers เปิดเที่ยว · เช็กอิน beside the step", () => {
    const html = render(staffTrip());
    expect(rootTag(html)).toContain("border-brand");
    expect(rootTag(html)).toContain('data-check-in-open="true"');
    expect(html).toContain("เปิดเที่ยว · เช็กอิน");
    expect(/<a[^>]*data-testid="staff-trip-open"[^>]*>/.exec(html)?.[0]).toContain(
      'href="/staff/trips/trip1"',
    );
    expect(cardLink(html)).toBeNull();
    expect(html).toContain("เช็กอิน 12/18");
  });

  it("shows the waiting step as a short grey outline button", () => {
    const html = render(staffTrip());
    expect(stepTag(html)).toContain('disabled=""');
    expect(stepTag(html)).toContain("border-divider");
    expect(stepTag(html)).toContain("text-faint");
    expect(stepTag(html)).not.toContain("bg-brand");
    expect(stepTag(html)).toContain("whitespace-nowrap");
    expect(stepText(html)).toBe("ออกแล้ว · 07:55");
  });

  it("shows the bar even before anyone has checked in", () => {
    expect(render(staffTrip({ checkedIn: 0 }))).toContain("staff-trip-checkin-bar");
  });

  it("enables ออกแล้ว once the server allows it", () => {
    const html = render(staffTrip({ allowedSteps: ["departed"] }));
    expect(stepTag(html)).not.toContain('disabled=""');
    expect(stepTag(html)).toContain("bg-brand");
    expect(stepText(html)).toBe("ออกแล้ว");
  });
});

describe("StaffTripRow card, window not open", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(BEFORE_WINDOW);
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("makes the card itself the link, with no open-trip button", () => {
    const html = render(staffTrip({ checkedIn: 0 }));
    expect(rootTag(html)).toContain("border-line");
    expect(rootTag(html)).not.toContain("border-brand");
    expect(html).not.toContain("staff-trip-open");
    const link = cardLink(html);
    expect(link?.[0]).toContain('href="/staff/trips/trip1"');
    expect(link?.[0]).toContain(
      'aria-label="ดูเที่ยว 08:00 → 20:00 กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)"',
    );
    expect(link?.[0]).toContain("focus-visible:outline-2");
    // Buttons stay outside the link.
    expect(link?.[1]).not.toContain("<button");
  });

  it("shows when check-in opens and no bar while nobody has checked in", () => {
    const html = render(staffTrip({ checkedIn: 0 }));
    expect(html).toContain("เปิดเช็กอิน 06:00");
    expect(html).not.toContain("staff-trip-checkin-bar");
  });

  it("shows the waiting step alone, full width, with its long label", () => {
    const html = render(staffTrip({ checkedIn: 0 }));
    expect(stepTag(html)).toContain('disabled=""');
    expect(stepTag(html)).toContain("flex-1");
    expect(stepTag(html)).toContain("border-divider");
    expect(stepText(html)).toBe("ออกแล้ว · กดได้ตั้งแต่ 07:55");
  });

  it("offers only the card link on a cancelled trip: no button, count or bar", () => {
    const html = render(staffTrip({ status: "cancelled", checkedIn: 0, passengers: 0 }));
    expect(cardLink(html)).not.toBeNull();
    expect(html).not.toContain("<button");
    expect(html).not.toContain("staff-trip-open");
    expect(html).not.toContain("staff-trip-checkin");
  });

  it("marks a carried-over departed trip, offers ถึงแล้ว and keeps the count without a bar", () => {
    const html = render(
      staffTrip({
        status: "departed",
        carriedOver: true,
        departureAt: "2026-12-06T13:00:00Z",
        arrivalAt: "2026-12-06T23:00:00Z",
        allowedSteps: ["completed", "scheduled"],
      }),
    );
    expect(html).toContain("จากเมื่อวาน · ข้ามคืน");
    expect(stepText(html)).toBe("ถึงแล้ว");
    expect(stepTag(html)).not.toContain('disabled=""');
    expect(stepTag(html)).toContain("flex-1");
    expect(cardLink(html)).not.toBeNull();
    expect(html).not.toContain("staff-trip-open");
    expect(html).toContain("เช็กอิน 12/18");
    expect(html).not.toContain("staff-trip-checkin-bar");
  });

  it("offers a one-step undo on a completed trip", () => {
    const html = render(staffTrip({ status: "completed", allowedSteps: ["departed"] }));
    expect(html).toContain("ย้อนเป็นออกแล้ว");
    expect(html).toContain('data-testid="undo-icon"');
    expect(html).not.toContain("↶");
    expect(stepTag(html)).toBe("");
    expect(cardLink(html)).not.toBeNull();
  });

  it("shows no step button without the permission", () => {
    const html = render(staffTrip({ allowedSteps: ["departed"] }), false);
    expect(stepTag(html)).toBe("");
  });
});

describe("StaffTripRow table row", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("styles the window-open row as the brand link with › on a highlighted row", () => {
    vi.useFakeTimers();
    vi.setSystemTime(WINDOW_OPEN);
    const html = render(staffTrip(), true, "row");
    expect(rootTag(html)).toContain("bg-surface-muted");
    const link = /<a[^>]*data-testid="staff-trip-open"[^>]*>([\s\S]*?)<\/a>/.exec(html);
    expect(link?.[0]).toContain("text-brand");
    expect(link?.[0]).toContain("after:inset-0");
    expect(link?.[1]).toContain("›");
  });

  it("keeps other rows clickable but in ink, without ›", () => {
    vi.useFakeTimers();
    vi.setSystemTime(BEFORE_WINDOW);
    const html = render(staffTrip({ checkedIn: 0 }), true, "row");
    expect(rootTag(html)).not.toContain("bg-surface-muted");
    const link = /<a[^>]*data-testid="staff-trip-open"[^>]*>([\s\S]*?)<\/a>/.exec(html);
    expect(link?.[0]).toContain('href="/staff/trips/trip1"');
    expect(link?.[0]).toContain("text-ink");
    expect(link?.[0]).toContain("hover:underline");
    expect(link?.[1]).not.toContain("›");
    expect(html).toContain("0/18 · เปิด 06:00");
    expect(html).not.toContain("staff-trip-checkin-bar");
  });

  it("puts the waiting time in the small step button's title and sr-only text, not a line", () => {
    vi.useFakeTimers();
    vi.setSystemTime(WINDOW_OPEN);
    const html = render(staffTrip(), true, "row");
    expect(stepTag(html)).toContain('title="กดได้ตั้งแต่ 07:55"');
    expect(stepTag(html)).toContain("min-h-8");
    expect(stepText(html)).toBe("ออกแล้ว");
    expect(html).toContain('<span class="sr-only"> · กดได้ตั้งแต่ 07:55</span>');
    expect(html.match(/กดได้ตั้งแต่ 07:55/g)).toHaveLength(2);
  });

  it("shows ถึงแล้ว as a small primary step", () => {
    const html = render(
      staffTrip({ status: "departed", allowedSteps: ["completed", "scheduled"] }),
      true,
      "row",
    );
    expect(stepText(html)).toBe("ถึงแล้ว");
    expect(html).toContain(">12/18</b>");
    expect(html).not.toContain("staff-trip-checkin-bar");
    expect(stepTag(html)).toContain("bg-brand");
    expect(stepTag(html)).toContain("min-h-8");
    expect(stepTag(html)).not.toContain('disabled=""');
  });
});

describe("StaffTripList province filter", () => {
  const list = (trips: StaffTripView[]) =>
    renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={th}>
        <StaffTripList
          trips={trips}
          province=""
          onProvince={() => undefined}
          busyId={null}
          canStep
          onStep={() => undefined}
        />
      </NextIntlClientProvider>,
    );

  it("shows the origin-province dropdown when the list spans two provinces", () => {
    const html = list([
      staffTrip({ id: "a" }),
      staffTrip({
        id: "b",
        origin: {
          id: "x",
          nameTh: "อาเขต",
          nameEn: null,
          province: "เชียงใหม่",
          provinceEn: null,
          address: "ถนนทดสอบ",
        },
      }),
    ]);
    expect(html).toContain('data-testid="staff-province-filter"');
  });

  it("shows none for a single origin province", () => {
    const html = list([staffTrip({ id: "a" }), staffTrip({ id: "b" })]);
    expect(html).not.toContain("staff-province-filter");
  });
});

describe("StaffTripList table", () => {
  const html = () =>
    renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={th}>
        <StaffTripList
          trips={[staffTrip()]}
          province=""
          onProvince={() => undefined}
          busyId={null}
          canStep
          onStep={() => undefined}
        />
      </NextIntlClientProvider>,
    );
  const table = () => /<table[\s\S]*<\/table>/.exec(html())?.[0] ?? "";
  const cards = () => /<ul[\s\S]*?<\/ul>/.exec(html())?.[0] ?? "";

  it("has the columns เวลา | เส้นทาง | ขาย | เช็กอิน | สถานะ | (action for screen readers)", () => {
    const headers = [...table().matchAll(/<th[ >][^>]*>([\s\S]*?)<\/th>/g)].map((m) => m[1] ?? "");
    expect(headers.slice(0, 5)).toEqual(["เวลา", "เส้นทาง", "ขาย", "เช็กอิน", "สถานะ"]);
    expect(headers[5]).toBe('<span class="sr-only">ขั้นถัดไป</span>');
    expect(headers).toHaveLength(6);
  });

  it("drops the bus from the table but keeps it on the mobile card", () => {
    expect(table()).not.toContain("รถ 11-1113");
    expect(cards()).toContain("รถ 11-1113");
  });

  it("keeps the route on one line", () => {
    expect(/<td class="[^"]*whitespace-nowrap[^"]*"><a[^>]*staff-trip-open/.test(table())).toBe(
      true,
    );
  });
});
