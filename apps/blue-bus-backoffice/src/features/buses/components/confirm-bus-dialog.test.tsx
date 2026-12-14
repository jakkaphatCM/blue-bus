import { describe, expect, it } from "vitest";
import { busInUse, text, unusedBus, wrap } from "./bus-detail.fixtures";
import { ConfirmBusDialog } from "./confirm-bus-dialog";

const props = { onConfirm: () => Promise.resolve(), onClose: () => undefined };

describe("ConfirmBusDialog", () => {
  it("lists what the deactivation leaves: the slots and both trip groups, counted", () => {
    const html = wrap(<ConfirmBusDialog action="deactivate" bus={busInUse} {...props} />);
    const words = text(html);
    expect(words).toContain("ปิดใช้งานรถ 11-1101 กรุงเทพมหานคร?");
    expect(words).toContain("ตารางเดินรถที่เปิดอยู่ 1 ตารางจะหยุดสร้างเที่ยวใหม่");
    expect(words).toContain("เที่ยวที่มีผู้จอง 3 เที่ยวยังวิ่งด้วยรถคันนี้");
    expect(words).toContain("เที่ยวที่ยังไม่มีผู้จอง 11 เที่ยวย้ายไปรถคันอื่นได้");
    expect(words).toContain("เปิดใช้งานกลับได้ทุกเมื่อ");
  });

  it("leaves out the groups an unused bus does not have", () => {
    const words = text(wrap(<ConfirmBusDialog action="deactivate" bus={unusedBus} {...props} />));
    expect(words).toContain("ใช้รถคันนี้กับตารางเดินรถหรือเที่ยวใหม่ไม่ได้");
    expect(words).not.toContain("ตารางเดินรถที่เปิดอยู่");
    expect(words).not.toContain("เที่ยวที่มีผู้จอง");
  });

  it("asks to confirm the delete, naming the plate", () => {
    const html = wrap(<ConfirmBusDialog action="delete" bus={unusedBus} {...props} />);
    expect(html).toContain('data-testid="bus-delete-dialog"');
    expect(text(html)).toContain("ลบรถ 12-3456 เชียงใหม่?");
  });
});
