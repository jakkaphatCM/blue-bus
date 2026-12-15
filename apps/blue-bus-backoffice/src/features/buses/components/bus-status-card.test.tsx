import { describe, expect, it, vi } from "vitest";
import { busInUse, button, text, unusedBus, wrap } from "./bus-detail.fixtures";
import { BusStatusPanel } from "./bus-status-card";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn(), push: vi.fn() }) }));

// The panel gets the open dialog as a prop, so "opens a confirm" is read as
// "the button is enabled" plus the dialog test. The delete's order (settle the
// detail, then leave) lives in useDeleteBus's onSuccess and is tested in
// use-buses.test.ts, as the routes feature does.

const panel = (bus = busInUse) => wrap(<BusStatusPanel bus={bus} onOpen={() => undefined} />);

describe("BusStatusPanel", () => {
  it("groups the upcoming trips into booked and movable, with their counts", () => {
    const html = panel();
    expect(text(html)).toContain("รถคันนี้ยังถูกใช้อยู่ ถ้าปิดใช้งาน:");
    expect(text(html)).toContain("ตารางเดินรถที่เปิดอยู่ (1) · จะไม่สร้างเที่ยวใหม่");
    expect(text(html)).toContain("เที่ยวที่มีผู้จอง (3) · วิ่งด้วยรถคันนี้ตามเดิม");
    expect(text(html)).toContain("เที่ยวที่ยังไม่มีผู้จอง (11) · ย้ายไปรถคันอื่นได้");
  });

  it("names each slot with its time, days and stations", () => {
    const html = panel();
    expect(text(html)).toContain("21:00 · ทุกวัน · กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต)");
    expect(html).toContain('href="/admin/schedules?view=buses"');
  });

  it("puts a trip-edit link on each movable row and the bookings on each booked row", () => {
    const html = panel();
    const movable = html.match(/data-testid="bus-movable-trip"[\s\S]*?<\/li>/g) ?? [];
    expect(movable.length).toBeGreaterThan(0);
    for (const row of movable) {
      expect(row).toMatch(/<a[^>]*href="\/admin\/trips\/t\d+"[^>]*>แก้ไขเที่ยว/);
    }
    expect(text(html)).toContain("14 ธ.ค. 21:00 · กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต)");
    expect(text(html)).toContain("มีผู้จอง 12");
  });

  it("links each booked row to its trip page, not to the trip edit", () => {
    const rows = panel().match(/data-testid="bus-booked-trip"[\s\S]*?<\/li>/g) ?? [];
    expect(rows).toHaveLength(2);
    for (const row of rows) {
      expect(row).toMatch(/<a[^>]*href="\/admin\/trips\/t\d+"[^>]*>ดูเที่ยว ›/);
      expect(row).not.toContain("แก้ไขเที่ยว");
    }
  });

  it("leaves out มีผู้จอง on a trip that cannot move but has no booked seat", () => {
    const [first] = busInUse.upcomingTrips;
    if (!first) throw new Error("fixture");
    const held = { ...first, id: "t99", booked: 0, movable: false };
    const html = panel({ ...busInUse, upcomingTrips: [held] });
    const row = /data-testid="bus-booked-trip"[\s\S]*?<\/li>/.exec(html)?.[0] ?? "";
    expect(row).toContain("ดูเที่ยว");
    expect(row).not.toContain("มีผู้จอง");
  });

  it("shows only the slot count on a bus with slots and no trip", () => {
    const html = panel({ ...busInUse, upcomingTrips: [] });
    expect(html).toMatch(/<button[^>]*aria-expanded="false"[^>]*>แสดงทั้งหมด \(1\)<\/button>/);
  });

  it("keeps the booked note with the rows on a narrow screen", () => {
    const html = panel();
    expect(html).toMatch(/<p class="[^"]*max-md:hidden[^"]*">ถ้ารถใช้ไม่ได้/);
  });

  it("says a booked trip must be cancelled if the bus cannot run", () => {
    const html = panel();
    const booked = /data-testid="bus-booked-trips"[\s\S]*?data-testid="bus-movable-trips"/.exec(
      html,
    )?.[0];
    expect(booked).toContain("ถ้ารถใช้ไม่ได้ ต้องยกเลิกเที่ยว (คืนเงินและส่งอีเมลให้ลูกค้า)");
  });

  it("collapses the long groups behind แสดงทั้งหมด", () => {
    const html = panel();
    expect(text(html)).toContain("+ อีก 1 เที่ยว");
    expect(text(html)).toContain("+ อีก 9 เที่ยว");
    // 1 slot + 14 trips: the slots are hidden on a narrow screen too.
    expect(html).toMatch(/<button[^>]*aria-expanded="false"[^>]*>แสดงทั้งหมด \(15\)<\/button>/);
  });

  it("says nothing uses an unused bus", () => {
    const html = panel(unusedBus);
    expect(text(html)).toContain("ยังไม่มีตารางเดินรถหรือเที่ยวรถใช้รถคันนี้");
    expect(html).not.toContain('data-testid="bus-in-use"');
  });

  it("always allows the deactivation, even while the bus is in use", () => {
    expect(button(panel(), "bus-deactivate")).not.toContain('disabled=""');
    expect(button(panel(unusedBus), "bus-deactivate")).not.toContain('disabled=""');
  });

  it("disables the delete with the reason when the bus has trips", () => {
    const html = panel();
    expect(button(html, "bus-delete")).toContain('disabled=""');
    expect(text(html)).toContain("ลบไม่ได้: รถคันนี้มีเที่ยวรถแล้ว 65 เที่ยว");
  });

  it("allows the delete of an unused bus", () => {
    const html = panel(unusedBus);
    expect(button(html, "bus-delete")).not.toContain('disabled=""');
    expect(html).not.toContain('data-testid="bus-delete-blocked"');
  });

  it("keeps the slots and trips of an inactive bus, with the trip links", () => {
    const html = panel({ ...busInUse, status: "inactive" });
    expect(text(html)).toContain("รถคันนี้ปิดใช้งานแล้ว เที่ยวด้านล่างยังใช้รถคันนี้อยู่");
    expect(text(html)).not.toContain("รถคันนี้ยังถูกใช้อยู่ ถ้าปิดใช้งาน:");
    expect(text(html)).toContain("ตารางเดินรถที่เปิดอยู่ (1) · วันที่ไม่ได้สร้างจะขึ้นว่า รถปิดใช้งาน");
    expect(text(html)).toContain("เที่ยวที่มีผู้จอง (3) · วิ่งด้วยรถคันนี้ตามเดิม");
    const movable = html.match(/data-testid="bus-movable-trip"[\s\S]*?<\/li>/g) ?? [];
    expect(movable).toHaveLength(2);
    for (const row of movable) {
      expect(row).toMatch(/<a[^>]*href="\/admin\/trips\/t\d+"[^>]*>แก้ไขเที่ยว/);
    }
    expect(text(html)).toContain("ตารางเดินรถที่เปิดอยู่จะสร้างเที่ยวในวันที่ขาดไปทันที");
    expect(button(html, "bus-activate")).not.toBe("");
  });

  it("names the timetable, not trips, on an inactive bus that has only active slots left", () => {
    const html = panel({ ...busInUse, status: "inactive", upcomingTrips: [] });
    expect(text(html)).toContain("รถคันนี้ปิดใช้งานแล้ว ตารางเดินรถด้านล่างยังใช้รถคันนี้อยู่");
    expect(text(html)).not.toContain("เที่ยวด้านล่าง");
  });

  it("names the trips on an inactive bus with upcoming trips and no slot", () => {
    const html = panel({ ...busInUse, status: "inactive", activeSchedules: [] });
    expect(text(html)).toContain("รถคันนี้ปิดใช้งานแล้ว เที่ยวด้านล่างยังใช้รถคันนี้อยู่");
  });

  it("lists nothing on an inactive bus nothing uses", () => {
    const html = panel({ ...unusedBus, status: "inactive" });
    expect(html).not.toContain('data-testid="bus-in-use"');
    expect(button(html, "bus-activate")).not.toBe("");
  });

  it("offers เปิดใช้งานรถ on an inactive bus instead of the deactivation", () => {
    const html = panel({ ...busInUse, status: "inactive" });
    expect(button(html, "bus-activate")).not.toBe("");
    expect(text(html)).toContain("เปิดใช้งานรถ");
    expect(html).not.toContain('data-testid="bus-deactivate"');
  });
});
