import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { OneTimePasswordPanel } from "./one-time-password-panel";

function render(variant: "created" | "reset") {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <OneTimePasswordPanel variant={variant} name="สมชาย ใจดี" password="Kp7m-Qw4z-Tx9d" />
    </NextIntlClientProvider>,
  );
}

describe("OneTimePasswordPanel", () => {
  it("created: the C2 copy, the password and the copy button", () => {
    const html = render("created");
    expect(html).toContain("เพิ่ม สมชาย ใจดี แล้ว");
    expect(html).toContain("แจ้งอีเมลและรหัสผ่านนี้ให้พนักงาน รหัสจะแสดงครั้งเดียว ปิดหน้านี้แล้วดูอีกไม่ได้");
    expect(html).toMatch(/data-testid="one-time-password"[^>]*>Kp7m-Qw4z-Tx9d</);
    expect(html).toMatch(/data-testid="one-time-password-copy"[^>]*>คัดลอก</);
    expect(html).toMatch(/<h2[^>]*>เพิ่ม สมชาย ใจดี แล้ว<\/h2>/);
  });
  it("puts the copy button inside the dashed box, right after the password", () => {
    const html = render("created");
    expect(html).toMatch(
      /<div class="[^"]*border-dashed[^"]*"><code[^>]*data-testid="one-time-password"[^>]*>Kp7m-Qw4z-Tx9d<\/code><button[^>]*data-testid="one-time-password-copy"/,
    );
  });
  it("reserves no visible space for the copy status: an empty sr-only live region", () => {
    const html = render("reset");
    expect(html).toMatch(/<p role="status" class="[^"]*\bsr-only\b[^"]*"><\/p>/);
    expect(html).not.toContain("min-h-5");
  });
  it("reset: the R2 copy names the member", () => {
    const html = render("reset");
    expect(html).toContain(
      "ตั้งรหัสผ่านใหม่แล้ว สมชาย ใจดี หลุดจากระบบทุกเครื่อง แจ้งรหัสนี้ให้ สมชาย ใจดี (แสดงครั้งเดียว)",
    );
    expect(html).toContain("Kp7m-Qw4z-Tx9d");
    expect(html).not.toContain("เพิ่ม สมชาย ใจดี แล้ว");
    // A note line inside the account card, not a second heading in its section.
    expect(html).not.toContain("<h2");
    expect(html).not.toContain("<section");
    expect(html).toMatch(/<p class="[^"]*bg-success-subtle[^"]*">ตั้งรหัสผ่านใหม่แล้ว/);
  });
});
