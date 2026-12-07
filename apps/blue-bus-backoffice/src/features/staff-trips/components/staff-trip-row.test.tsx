import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffTripView } from "../types";
import { staffTrip } from "../utils/test-staff-trip";
import { StaffTripList } from "./staff-trip-list";
import { StaffTripRow } from "./staff-trip-row";

function render(trip: StaffTripView, canStep = true): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <StaffTripRow
        trip={trip}
        layout="card"
        busy={false}
        canStep={canStep}
        onStep={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

const stepTag = (html: string) =>
  /<button[^>]*data-testid="staff-trip-step"[^>]*>/.exec(html)?.[0] ?? "";

describe("StaffTripRow check-in", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("shows the check-in count and a link to the trip page", () => {
    const html = render(staffTrip());
    expect(html).toContain("เช็กอิน 12/18");
    expect(html).toContain('href="/staff/trips/trip1"');
    expect(html).toContain("เปิดเที่ยว · เช็กอิน");
  });

  it("shows when check-in opens until then", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-06T22:00:00Z"));
    const early = render(staffTrip({ checkedIn: 0 }));
    expect(early).toContain("เปิดเช็กอิน 06:00");
    vi.setSystemTime(new Date("2026-12-06T23:00:00Z"));
    expect(render(staffTrip({ checkedIn: 0 }))).not.toContain("เปิดเช็กอิน");
  });

  it("offers only ดูเที่ยว, with no check-in count or bar, on a cancelled trip", () => {
    const html = render(staffTrip({ status: "cancelled", checkedIn: 0, passengers: 0 }));
    expect(html).toContain("ดูเที่ยว");
    expect(html).not.toContain("เปิดเที่ยว");
    expect(html).not.toContain("เช็กอิน 0/0");
    expect(html).not.toContain("staff-trip-checkin");
  });

  it("keeps the link on a trip with no step", () => {
    const html = render(staffTrip({ status: "completed" }));
    expect(html).toContain('href="/staff/trips/trip1"');
  });
});

describe("StaffTripRow", () => {
  it("marks a carried-over trip and offers ถึงแล้ว", () => {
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
    expect(html).toContain(">ถึงแล้ว</button>");
    expect(stepTag(html)).not.toContain('disabled=""');
  });

  it("shows a disabled ออกแล้ว with the time it opens before the depart window", () => {
    const html = render(staffTrip({ allowedSteps: [] }));
    expect(html).not.toContain("จากเมื่อวาน");
    expect(stepTag(html)).toContain('disabled=""');
    expect(html).toContain("ออกแล้ว · กดได้ตั้งแต่ 07:55");
  });

  it("enables ออกแล้ว once the server allows it", () => {
    const html = render(staffTrip({ allowedSteps: ["departed"] }));
    expect(stepTag(html)).not.toContain('disabled=""');
    expect(html).toContain(">ออกแล้ว</button>");
    expect(html).not.toContain("กดได้ตั้งแต่");
  });

  it("offers a one-step undo on a completed trip", () => {
    const html = render(staffTrip({ status: "completed", allowedSteps: ["departed"] }));
    expect(html).toContain("ย้อนเป็นออกแล้ว");
    expect(stepTag(html)).toBe("");
  });

  it("shows no step button without the permission", () => {
    const html = render(staffTrip({ allowedSteps: ["departed"] }), false);
    expect(stepTag(html)).toBe("");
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
        origin: { id: "x", nameTh: "อาเขต", nameEn: null, province: "เชียงใหม่" },
      }),
    ]);
    expect(html).toContain('data-testid="staff-province-filter"');
  });

  it("shows none for a single origin province", () => {
    const html = list([staffTrip({ id: "a" }), staffTrip({ id: "b" })]);
    expect(html).not.toContain("staff-province-filter");
  });
});
