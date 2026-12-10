import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffMember } from "../types";
import { AccountCard } from "./account-card";

const member: StaffMember = {
  id: "01HX",
  name: "สมชาย ใจดี",
  email: "somchai@bluebus.local",
  preset: "checker",
  status: "active",
  homeStations: [],
  upcomingTrips: 0,
};

function render(m: StaffMember) {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <AccountCard member={m} />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

describe("AccountCard", () => {
  it("active: name, read-only email, reset button and deactivate (not activate)", () => {
    const html = render(member);
    expect(html).toContain("สมชาย ใจดี");
    expect(html).toContain("somchai@bluebus.local");
    expect(html).toContain('data-testid="account-name-edit"');
    expect(html).toContain('data-testid="account-reset-password"');
    expect(html).toContain("ตั้งรหัสผ่านใหม่");
    expect(html).toContain("ปิดบัญชีแล้วพนักงานหลุดจากระบบทันที ประวัติการเช็กอินยังอยู่");
    expect(html).toContain('data-testid="account-deactivate"');
    expect(html).not.toContain("เปิดใช้งานอีกครั้ง");
    expect(html).not.toContain('data-testid="account-activate"');
  });
  it("inactive: activate with its hint, no deactivate", () => {
    const html = render({ ...member, status: "inactive" });
    expect(html).toContain("เปิดใช้งานอีกครั้ง");
    expect(html).toContain('data-testid="account-activate"');
    expect(html).toContain("เปิดแล้วพนักงานเข้าสู่ระบบด้วยรหัสเดิมได้ สถานีประจำและเที่ยวที่มอบหมายกลับมามีผล");
    expect(html).not.toContain("ปิดบัญชี");
    expect(html).not.toContain('data-testid="account-deactivate"');
  });
  it("shows no dialog or password panel on first render", () => {
    const html = render(member);
    expect(html).not.toContain("<dialog");
    expect(html).not.toContain('data-testid="one-time-password"');
  });
});
