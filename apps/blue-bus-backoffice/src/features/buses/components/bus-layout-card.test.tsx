import { describe, expect, it } from "vitest";
import { busInUse, button, text, unusedBus, wrap } from "./bus-detail.fixtures";
import { BusLayoutCard } from "./bus-layout-card";
import { BusInfoCard } from "./bus-info-card";

describe("BusLayoutCard", () => {
  it("offers the layout edit while the bus has no trip, with the layout and the seats", () => {
    const html = wrap(<BusLayoutCard bus={unusedBus} />);
    expect(button(html, "bus-edit-layout")).not.toBe("");
    expect(text(html)).toContain("แก้ผังที่นั่ง");
    expect(text(html)).toContain("2-1 · 10 แถว · 30 ที่นั่ง");
    expect(text(html)).toContain("แก้ผังได้จนกว่ารถคันนี้จะมีเที่ยวแรก");
    expect(html.match(/data-testid="seat-preview-seat"/g)).toHaveLength(30);
  });

  it("explains the lock with the trip count instead of offering the edit", () => {
    const html = wrap(<BusLayoutCard bus={busInUse} />);
    expect(html).not.toContain('data-testid="bus-edit-layout"');
    expect(html).toContain('data-testid="bus-layout-locked"');
    expect(text(html)).toContain("🔒");
    expect(text(html)).toContain("มีเที่ยวรถแล้ว (65 เที่ยว)");
    expect(text(html)).not.toContain("ตลอด");
  });
});

describe("BusInfoCard", () => {
  it("shows the plate and the type, with the edit button", () => {
    const html = wrap(<BusInfoCard bus={busInUse} />);
    expect(text(html)).toContain("11-1101 กรุงเทพมหานคร");
    expect(text(html)).toContain("VIP");
    expect(button(html, "bus-edit-info")).not.toBe("");
  });
});
