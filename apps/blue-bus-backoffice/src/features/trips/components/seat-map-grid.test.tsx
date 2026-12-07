import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { seatMap } from "../utils/test-seat-map";
import { SeatLegend, SeatMapGrid } from "./seat-map-grid";

function render(selected: string[], editable = true, focused: string | null = null): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th}>
      <SeatMapGrid
        map={seatMap()}
        selected={new Set(selected)}
        editable={editable}
        focused={focused}
        onSeat={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

/** The opening tag of the seat button `seatNo`. */
function seatTag(html: string, seatNo: string): string {
  const match = new RegExp(`<button[^>]*data-testid="seat-${seatNo}"[^>]*>`).exec(html);
  if (!match) throw new Error(`no seat ${seatNo}`);
  return match[0];
}

describe("SeatMapGrid", () => {
  it("draws a blocked seat with the blocked look and says so in its label", () => {
    const tag = seatTag(render([]), "8A");
    expect(tag).toContain('data-look="blocked"');
    expect(tag).toContain("seat-stripes");
    expect(tag).toMatch(/aria-label="[^"]*8A[^"]*บล็อก[^"]*"/);
  });

  it("marks the bus front before the first seat", () => {
    const html = render([]);
    const front = html.indexOf("หน้ารถ");
    expect(front).toBeGreaterThan(-1);
    expect(front).toBeLessThan(html.indexOf('data-testid="seat-7A"'));
  });

  it("marks a selected seat as a pressed toggle", () => {
    const html = render(["7A"]);
    expect(seatTag(html, "7A")).toContain('aria-pressed="true"');
    expect(seatTag(html, "7B")).toContain('aria-pressed="false"');
    expect(seatTag(html, "8A")).toContain('aria-pressed="false"');
  });

  it("lets a booked or awaiting-payment seat open its booking, and disables a customer hold", () => {
    const html = render([]);
    for (const no of ["8B", "8C"]) {
      expect(seatTag(html, no)).not.toContain("aria-pressed");
      expect(seatTag(html, no)).not.toContain(' disabled=""');
    }
    expect(seatTag(html, "8C")).toContain('data-look="pending"');
    expect(seatTag(html, "7C")).toContain('data-look="held"');
    expect(seatTag(html, "7C")).toContain(' disabled=""');
  });

  it("marks the seat whose booking is shown", () => {
    expect(seatTag(render([], true, "8B"), "8B")).toContain('aria-expanded="true"');
  });

  it("offers no toggles on a read-only map", () => {
    const html = render(["7A"], false);
    expect(html).not.toContain("aria-pressed");
    expect(seatTag(html, "7A")).toContain(' disabled=""');
    expect(seatTag(html, "8A")).toContain(' disabled=""');
    expect(seatTag(html, "8B")).not.toContain(' disabled=""');
  });

  it("splits each row at the aisle", () => {
    const html = render([]);
    const row = html.slice(
      html.indexOf('data-testid="seat-7A"'),
      html.indexOf('data-testid="seat-8A"'),
    );
    expect(row.indexOf("seat-7B")).toBeLessThan(row.indexOf("seat-aisle"));
    expect(row.indexOf("seat-aisle")).toBeLessThan(row.indexOf("seat-7C"));
  });
});

describe("SeatLegend", () => {
  it("lists the five seat looks", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="th" messages={th}>
        <SeatLegend />
      </NextIntlClientProvider>,
    );
    expect(html.match(/<li/g)).toHaveLength(5);
    for (const label of ["ว่าง", "จองแล้ว", "รอจ่าย", "ลูกค้ากำลังเลือก", "บล็อก"]) {
      expect(html).toContain(label);
    }
  });
});
