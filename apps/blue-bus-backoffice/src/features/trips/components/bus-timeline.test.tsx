import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { BusTimeline } from "./bus-timeline";

function render(slots: Parameters<typeof BusTimeline>[0]["slots"]): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <BusTimeline slots={slots} plate="10-1003 กรุงเทพมหานคร" />
    </NextIntlClientProvider>,
  );
}

function label(html: string, day: number): string {
  const m = new RegExp(`aria-label="([^"]*)"[^>]*data-testid="timeline-day-${String(day)}"`).exec(
    html,
  );
  return m?.[1] ?? "";
}

describe("BusTimeline", () => {
  it("labels each day track with its slot times and spills overnight into the next day", () => {
    const html = render([
      { departureTime: "21:00", durationMinutes: 570, weekdays: [7], active: true },
    ]);
    expect(label(html, 7)).toBe("อา.: 21:00");
    expect(label(html, 1)).toBe("จ.: ต่อจากเมื่อวานถึง 06:30");
    expect(label(html, 2)).toBe("อ.: ไม่มีรอบ");
  });

  it("marks a switched-off slot in the label and hatches its bar", () => {
    const html = render([
      { departureTime: "08:00", durationMinutes: 60, weekdays: [3], active: false },
    ]);
    expect(label(html, 3)).toBe("พ.: 08:00 (ปิดอยู่)");
    expect(html).toContain('data-active="false"');
    expect(html).not.toContain('data-active="true"');
  });

  it("lists a day's slots in time order", () => {
    const html = render([
      { departureTime: "18:00", durationMinutes: 60, weekdays: [1], active: true },
      { departureTime: "06:00", durationMinutes: 60, weekdays: [1], active: true },
    ]);
    expect(label(html, 1)).toBe("จ.: 06:00, 18:00");
  });
});
