import { describe, expect, it } from "vitest";
import { button, text, unusedBus, wrap } from "./bus-detail.fixtures";
import { BusLayoutDialog } from "./bus-layout-dialog";

const noop = () => undefined;

describe("BusLayoutDialog", () => {
  it("says how the seat count changes and previews the new layout", () => {
    const html = wrap(
      <BusLayoutDialog bus={unusedBus} initial={{ layout: "2-2", rowCount: 11 }} onClose={noop} />,
    );
    expect(text(html)).toContain("จาก 30 เป็น 44 ที่นั่ง");
    expect(html).toMatch(/data-testid="bus-layout-capacity"[^>]*>[\s\S]*?44/);
    expect(html.match(/data-testid="seat-preview-seat"/g)).toHaveLength(44);
    expect(button(html, "bus-layout-submit")).not.toContain('disabled=""');
  });

  it("cannot save the layout the bus already has", () => {
    const html = wrap(<BusLayoutDialog bus={unusedBus} onClose={noop} />);
    expect(text(html)).not.toContain("จาก 30 เป็น");
    expect(button(html, "bus-layout-submit")).toContain('disabled=""');
    expect(/<input[^>]*data-testid="bus-layout-layout-2-1"[^>]*>/.exec(html)?.[0]).toContain(
      'checked=""',
    );
  });
});
