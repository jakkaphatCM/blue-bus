// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AuthUser } from "@/features/auth/server";
import type { Locale } from "@/i18n/locales";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import { PasswordCard } from "./password-card";

const changeAsync = vi.fn();
const forgotAsync = vi.fn();

vi.mock("../api/profile-api", () => ({
  useChangePassword: () => ({ mutateAsync: changeAsync }),
}));
vi.mock("@/features/auth", () => ({
  useForgotPassword: () => ({ mutateAsync: forgotAsync }),
}));

const USER: AuthUser = {
  id: "u1",
  name: "สมชาย ใจดี",
  email: "somchai@example.com",
  role: "customer",
  hasPassword: true,
  phone: null,
  language: "th",
};
const GOOGLE_USER: AuthUser = { ...USER, hasPassword: false };

function renderCard(user: AuthUser = USER, locale: Locale = "th") {
  return render(
    <NextIntlClientProvider locale={locale} messages={locale === "th" ? th : en}>
      <PasswordCard user={user} />
    </NextIntlClientProvider>,
  );
}

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function apiFailure(
  status: number,
  code: string,
  fields: { field: string; code: string }[] = [],
  headers: Record<string, string> = {},
) {
  return {
    isAxiosError: true,
    response: { status, headers, data: { error: { code, message: "x", fields } } },
  };
}

async function fill(current: string, next: string) {
  await userEvent.type(screen.getByLabelText("รหัสผ่านปัจจุบัน"), current);
  await userEvent.type(screen.getByLabelText("รหัสผ่านใหม่"), next);
}

beforeEach(() => {
  changeAsync.mockReset();
  forgotAsync.mockReset();
});
afterEach(cleanup);

describe("PasswordCard with a password", () => {
  it("has two password fields, each with a show/hide toggle", async () => {
    renderCard();
    const current = screen.getByLabelText<HTMLInputElement>("รหัสผ่านปัจจุบัน");
    const next = screen.getByLabelText<HTMLInputElement>("รหัสผ่านใหม่");
    expect(current.type).toBe("password");
    expect(next.type).toBe("password");
    expect(screen.getAllByRole("button", { name: /^แสดง / })).toHaveLength(2);
    await userEvent.click(screen.getByRole("button", { name: "แสดง รหัสผ่านใหม่" }));
    expect(next.type).toBe("text");
    expect(current.type).toBe("password");
    const toggle = screen.getByRole("button", { name: "แสดง รหัสผ่านใหม่" });
    expect(toggle.getAttribute("aria-pressed")).toBe("true");
    expect(toggle.textContent).toBe("ซ่อน");
  });

  it("validates the new password length without calling the API", async () => {
    renderCard();
    await fill("oldpass1", "short");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    expect(await screen.findByTestId("field-error-newPassword")).toBeTruthy();
    expect(changeAsync).not.toHaveBeenCalled();
  });

  it("shows a wrong current password under the current field, gently", async () => {
    changeAsync.mockRejectedValue(
      apiFailure(422, "CURRENT_PASSWORD_INVALID", [
        { field: "currentPassword", code: "CURRENT_PASSWORD_INVALID" },
      ]),
    );
    renderCard();
    await fill("wrong", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    const err = await screen.findByTestId("field-error-currentPassword");
    expect(err.textContent).toBe("รหัสผ่านปัจจุบันไม่ถูกต้อง");
    expect(screen.queryByTestId("form-error")).toBeNull();
  });

  it("puts CURRENT_PASSWORD_INVALID under the field even without a fields entry", async () => {
    changeAsync.mockRejectedValue(apiFailure(422, "CURRENT_PASSWORD_INVALID"));
    renderCard();
    await fill("wrong", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    expect((await screen.findByTestId("field-error-currentPassword")).textContent).toBe(
      "รหัสผ่านปัจจุบันไม่ถูกต้อง",
    );
  });

  it("shows minutes from Retry-After on a 429, rounded up", async () => {
    changeAsync.mockRejectedValue(apiFailure(429, "RATE_LIMITED", [], { "retry-after": "841" }));
    renderCard();
    await fill("wrong", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("กรุณารอ 15 นาทีแล้วลองใหม่");
  });

  it("falls back to the generic rate-limit text without Retry-After", async () => {
    changeAsync.mockRejectedValue(apiFailure(429, "RATE_LIMITED"));
    renderCard();
    await fill("wrong", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    expect((await screen.findByRole("alert")).textContent).toContain(th.errors.RATE_LIMITED);
  });

  it("clears the fields and says other devices were signed out on success", async () => {
    changeAsync.mockResolvedValue(USER);
    renderCard();
    await fill("oldpass1", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "แสดง รหัสผ่านปัจจุบัน" }));
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).toBe("✓ เปลี่ยนรหัสผ่านแล้ว อุปกรณ์อื่นออกจากระบบแล้ว");
    });
    expect(changeAsync).toHaveBeenCalledWith({
      currentPassword: "oldpass1",
      newPassword: "newpassword1",
    });
    const current = screen.getByLabelText<HTMLInputElement>("รหัสผ่านปัจจุบัน");
    expect(current.value).toBe("");
    expect(current.type).toBe("password");
    expect(screen.getByLabelText<HTMLInputElement>("รหัสผ่านใหม่").value).toBe("");
  });

  it("hides the success note when typing again", async () => {
    changeAsync.mockResolvedValue(USER);
    renderCard();
    await fill("oldpass1", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).not.toBe("");
    });
    await userEvent.type(screen.getByLabelText("รหัสผ่านปัจจุบัน"), "x");
    expect(screen.getByRole("status").textContent).toBe("");
  });

  it("shows PASSWORD_NOT_SET as a form alert", async () => {
    changeAsync.mockRejectedValue(apiFailure(409, "PASSWORD_NOT_SET"));
    renderCard();
    await fill("oldpass1", "newpassword1");
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
    expect((await screen.findByTestId("form-error")).getAttribute("data-error-code")).toBe(
      "PASSWORD_NOT_SET",
    );
  });
});

describe("PasswordCard for a Google-only account", () => {
  it("explains and names the email", () => {
    renderCard(GOOGLE_USER);
    expect(screen.getByRole("heading", { name: "ตั้งรหัสผ่าน" })).toBeTruthy();
    expect(screen.getByText(/บัญชีนี้เข้าสู่ระบบด้วย Google/)).toBeTruthy();
    expect(screen.getByText(/somchai@example.com/)).toBeTruthy();
    expect(screen.queryByLabelText("รหัสผ่านปัจจุบัน")).toBeNull();
  });

  it("sends the link to the account email, then confirms and disables the button", async () => {
    forgotAsync.mockResolvedValue(undefined);
    renderCard(GOOGLE_USER);
    await userEvent.click(screen.getByRole("button", { name: "ส่งลิงก์ตั้งรหัสผ่าน" }));
    await waitFor(() => {
      expect(forgotAsync).toHaveBeenCalledWith({ email: "somchai@example.com" });
    });
    expect(await screen.findByText("✓ ส่งลิงก์แล้ว กรุณาตรวจสอบอีเมล")).toBeTruthy();
    expect(screen.getByRole("button", { name: "ส่งลิงก์ตั้งรหัสผ่าน" })).toHaveProperty("disabled", true);
  });

  it("shows an error and keeps the button usable when sending fails", async () => {
    forgotAsync.mockRejectedValue(apiFailure(500, "INTERNAL_SERVER_ERROR"));
    renderCard(GOOGLE_USER);
    await userEvent.click(screen.getByRole("button", { name: "ส่งลิงก์ตั้งรหัสผ่าน" }));
    expect(await screen.findByTestId("form-error")).toBeTruthy();
    expect(screen.getByRole("button", { name: "ส่งลิงก์ตั้งรหัสผ่าน" })).toHaveProperty("disabled", false);
  });

  it("shows minutes when the reset request is rate limited", async () => {
    forgotAsync.mockRejectedValue(apiFailure(429, "RATE_LIMITED", [], { "retry-after": "120" }));
    renderCard(GOOGLE_USER);
    await userEvent.click(screen.getByRole("button", { name: "ส่งลิงก์ตั้งรหัสผ่าน" }));
    expect((await screen.findByRole("alert")).textContent).toContain("กรุณารอ 2 นาที");
  });

  it("renders in English", () => {
    renderCard(GOOGLE_USER, "en");
    expect(screen.getByRole("button", { name: "Send set-password link" })).toBeTruthy();
  });
});
