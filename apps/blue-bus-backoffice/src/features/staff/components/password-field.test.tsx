import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { PasswordField } from "./password-field";

// No DOM environment in this app: the field is rendered to static markup and read as text.
function render(value: string, error?: string): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <PasswordField
        id="pw"
        label="รหัสผ่านเริ่มต้น"
        value={value}
        onChange={() => undefined}
        error={error}
      />
    </NextIntlClientProvider>,
  );
}

function tagOf(html: string, testId: string): string | undefined {
  return new RegExp(`<[a-z]+[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0];
}

describe("PasswordField", () => {
  it("shows the value in clear text with the hint, the toggle and the regenerate button", () => {
    const html = render("Kp7m-Qw4z-Tx9d");
    const input = tagOf(html, "pw");
    expect(input).toContain('type="text"');
    expect(input).toContain('value="Kp7m-Qw4z-Tx9d"');
    expect(html).toContain(th.staff.password.hint);
    expect(html).toMatch(/data-testid="pw-toggle"[^>]*>ซ่อน</);
    expect(html).toMatch(/data-testid="pw-regenerate"[^>]*>สุ่มใหม่</);
  });

  it("labels the toggle by its text alone and ties it to the input", () => {
    const toggle = tagOf(render("Kp7m-Qw4z-Tx9d"), "pw-toggle");
    expect(toggle).toContain('aria-controls="pw"');
    expect(toggle).not.toContain("aria-pressed");
  });

  it("shows the error instead of the hint", () => {
    const html = render("abc", "อย่างน้อย 8 ตัวอักษร");
    expect(html).toMatch(/data-testid="field-error-password"[^>]*>อย่างน้อย 8 ตัวอักษร</);
    expect(html).not.toContain(th.staff.password.hint);
  });
});
