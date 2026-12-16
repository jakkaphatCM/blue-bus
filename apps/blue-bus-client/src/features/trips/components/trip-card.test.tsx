import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { TripSummary } from "@/types/trip";
import messages from "../../../../messages/th.json";
import { TripCard, type TripCardProps } from "./trip-card";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};
const trip: TripSummary = {
  id: "T 1",
  departureAt: "2026-12-13T20:30:00+07:00",
  arrivalAt: "2026-12-14T06:00:00+07:00",
  price: "850.00",
  busType: "vip",
  layout: "2-1",
  origin: station,
  destination: station,
  seatsLeft: 19,
  capacity: 24,
};

function render(props: Partial<TripCardProps>) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      <ul>
        <TripCard trip={trip} {...props} />
      </ul>
    </NextIntlClientProvider>,
  );
}

describe("TripCard action", () => {
  it("links to the seat map by default", () => {
    expect(render({})).toContain('href="/trips/T%201/seats"');
  });
  it("renders a pressed button with the selected border when selected", () => {
    const html = render({ action: { kind: "select", selected: true, onSelect: () => undefined } });
    expect(html).toContain('aria-pressed="true"');
    expect(html).toContain("border-brand");
    expect(html).toContain("bg-brand-selected");
  });
  it("renders an unpressed button when not selected", () => {
    const html = render({ action: { kind: "select", selected: false, onSelect: () => undefined } });
    expect(html).toContain('aria-pressed="false"');
  });
  it("shows the reason and no button when blocked", () => {
    const html = render({
      action: {
        kind: "select",
        selected: false,
        onSelect: () => undefined,
        blocked: "beforeArrival",
      },
    });
    expect(html).toContain("ออกก่อนเที่ยวไปถึง");
    expect(html).not.toContain("<button");
    expect(html).not.toContain("เต็มแล้ว");
  });
});

describe("TripCard row layout", () => {
  const liClass = (html: string) => /<li[^>]*class="([^"]*)"/.exec(html)?.[1] ?? "";
  it("keeps the full-width row by default", () => {
    const cls = liClass(render({}));
    expect(cls).toContain("lg:grid-cols-[minmax(0,23.75rem)_1fr_7.5rem_8.75rem_9.375rem]");
    expect(cls).toContain("lg:gap-7");
    expect(cls).not.toContain("xl:grid-cols");
  });
  it("uses the narrower row beside the round-trip aside", () => {
    const html = render({
      narrow: true,
      action: { kind: "select", selected: false, onSelect: () => undefined },
    });
    const cls = liClass(html);
    expect(cls).not.toContain("23.75rem");
    expect(cls).toContain("lg:grid-cols-[5.5rem_minmax(0,1fr)_auto_7.5rem]");
    expect(cls).toContain("xl:grid-cols-[minmax(14rem,1fr)_5.5rem_4.5rem_6.5rem_7.5rem]");
    // The times take the whole first row below xl.
    expect(html).toContain("lg:col-span-4 xl:col-span-1");
  });
});
