// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AuthUser } from "@/features/auth/server";
import type { Locale } from "@/i18n/locales";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import { ProfileForm } from "./profile-form";

const mutateAsync = vi.fn();
const sessionUpdate = vi.fn();
const refresh = vi.fn();

vi.mock("../api/profile-api", () => ({
  useUpdateProfile: () => ({ mutateAsync }),
}));
vi.mock("next-auth/react", () => ({
  useSession: () => ({ update: sessionUpdate }),
}));
vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh }),
}));

const USER: AuthUser = {
  id: "u1",
  name: "สมชาย ใจดี",
  email: "somchai@example.com",
  role: "staff",
  hasPassword: true,
  phone: "0812345678",
  language: "th",
};

function renderForm(user: AuthUser = USER, locale: Locale = "th") {
  return render(
    <NextIntlClientProvider locale={locale} messages={locale === "th" ? th : en}>
      <ProfileForm user={user} />
    </NextIntlClientProvider>,
  );
}

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function apiFailure(fields: { field: string; code: string }[]) {
  return {
    isAxiosError: true,
    response: {
      status: 400,
      data: { error: { code: "VALIDATION_FAILED", message: "x", fields } },
    },
  };
}

beforeEach(() => {
  mutateAsync.mockReset();
  sessionUpdate.mockReset();
  refresh.mockReset();
  document.cookie = "bluebus-bo.locale=; max-age=0; path=/";
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("ProfileForm", () => {
  it("shows the email read-only with its note, and Save disabled until dirty", async () => {
    renderForm();
    const email = screen.getByLabelText("อีเมล");
    expect(email).toHaveProperty("readOnly", true);
    expect(screen.getByText("แก้ไขไม่ได้")).toBeTruthy();
    const save = screen.getByRole("button", { name: "บันทึก" });
    expect(save).toHaveProperty("disabled", true);
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    expect(save).toHaveProperty("disabled", false);
  });

  it("rejects an invalid phone without calling the API", async () => {
    renderForm();
    const phone = screen.getByLabelText(/เบอร์โทรศัพท์/);
    await userEvent.clear(phone);
    await userEvent.type(phone, "08123");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    expect(await screen.findByText(th.fieldErrors.INVALID_PHONE)).toBeTruthy();
    expect(mutateAsync).not.toHaveBeenCalled();
  });

  it("puts server field errors on their fields", async () => {
    mutateAsync.mockRejectedValue(apiFailure([{ field: "phone", code: "INVALID_PHONE" }]));
    renderForm();
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    const err = await screen.findByTestId("field-error-phone");
    expect(err.textContent).toBe(th.fieldErrors.INVALID_PHONE);
  });

  it("resets to the saved user, notes it, updates the session; refreshes for the header name", async () => {
    mutateAsync.mockResolvedValue({ ...USER, name: "สมศรี", phone: "0899999999" });
    renderForm();
    const name = screen.getByLabelText(/ชื่อ-นามสกุล/);
    await userEvent.clear(name);
    await userEvent.type(name, "สมศรี");
    const phone = screen.getByLabelText(/เบอร์โทรศัพท์/);
    await userEvent.clear(phone);
    await userEvent.type(phone, "089-999-9999");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).toBe("✓ บันทึกแล้ว");
    });
    expect(mutateAsync).toHaveBeenCalledWith({
      name: "สมศรี",
      phone: "089-999-9999",
      language: "th",
    });
    expect((phone as HTMLInputElement).value).toBe("0899999999");
    expect(sessionUpdate).toHaveBeenCalledWith({ name: "สมศรี", language: "th" });
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "บันทึก" })).toHaveProperty("disabled", true);
    await userEvent.type(name, "x");
    expect(screen.getByRole("status").textContent).toBe("");
  });

  it("writes the locale cookie and refreshes when the language changed", async () => {
    mutateAsync.mockResolvedValue({ ...USER, language: "en" });
    renderForm();
    await userEvent.click(screen.getByRole("radio", { name: "English" }));
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(refresh).toHaveBeenCalledTimes(1);
    });
    expect(document.cookie).toContain("bluebus-bo.locale=en");
    expect(sessionUpdate).toHaveBeenCalledWith({ name: USER.name, language: "en" });
  });

  it("writes exactly the locale cookie string when the language changed", async () => {
    const setCookie = vi.spyOn(document, "cookie", "set");
    mutateAsync.mockResolvedValue({ ...USER, language: "en" });
    renderForm();
    await userEvent.click(screen.getByRole("radio", { name: "English" }));
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(refresh).toHaveBeenCalled();
    });
    expect(setCookie).toHaveBeenCalledWith(
      "bluebus-bo.locale=en; path=/; max-age=31536000; samesite=lax",
    );
  });

  it("writes no cookie but still refreshes (header name) when only the name changed", async () => {
    const setCookie = vi.spyOn(document, "cookie", "set");
    mutateAsync.mockResolvedValue({ ...USER, name: "สมศรี" });
    renderForm();
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).not.toBe("");
    });
    expect(setCookie).not.toHaveBeenCalled();
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("refreshes only after the session update, so the header reads the new name", async () => {
    const order: string[] = [];
    sessionUpdate.mockImplementation(() => {
      order.push("update");
      return Promise.resolve();
    });
    refresh.mockImplementation(() => order.push("refresh"));
    mutateAsync.mockResolvedValue({ ...USER, name: "สมศรี" });
    renderForm();
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(order).toEqual(["update", "refresh"]);
    });
  });

  it("keeps a saved profile saved when the session update fails", async () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    sessionUpdate.mockRejectedValue(new Error("boom"));
    mutateAsync.mockResolvedValue({ ...USER, language: "en" });
    renderForm();
    await userEvent.click(screen.getByRole("radio", { name: "English" }));
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).toBe("✓ บันทึกแล้ว");
    });
    expect(screen.queryByTestId("form-error")).toBeNull();
    expect(document.cookie).toContain("bluebus-bo.locale=en");
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(warn).toHaveBeenCalled();
    warn.mockRestore();
  });

  it("hides the saved note once edits are made, even if they are reverted", async () => {
    mutateAsync.mockResolvedValue({ ...USER, name: "สมศรี" });
    renderForm();
    const name = screen.getByLabelText(/ชื่อ-นามสกุล/);
    await userEvent.clear(name);
    await userEvent.type(name, "สมศรี");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).not.toBe("");
    });
    await userEvent.type(name, "x");
    await userEvent.type(name, "{Backspace}");
    expect(screen.getByRole("status").textContent).toBe("");
  });

  it("saves the shown locale when the account has none", async () => {
    mutateAsync.mockResolvedValue({ ...USER, language: "th" });
    renderForm({ ...USER, language: null }, "th");
    expect(screen.getByRole("radio", { name: "ไทย" })).toHaveProperty("checked", true);
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    await userEvent.click(screen.getByRole("button", { name: "บันทึก" }));
    await waitFor(() => {
      expect(screen.getByRole("status").textContent).not.toBe("");
    });
    expect(mutateAsync).toHaveBeenCalledWith(expect.objectContaining({ language: "th" }));
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("follows a header language switch and saves the new language", async () => {
    mutateAsync.mockResolvedValue({ ...USER, language: "en" });
    const view = renderForm();
    await userEvent.type(screen.getByLabelText(/ชื่อ-นามสกุล/), "x");
    view.rerender(
      <NextIntlClientProvider locale="en" messages={en}>
        <ProfileForm user={USER} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByTestId("profile-language-en")).toHaveProperty("checked", true);
    expect(screen.getByLabelText<HTMLInputElement>(/Full name/).value).toBe(`${USER.name}x`);
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(mutateAsync).toHaveBeenCalledWith(expect.objectContaining({ language: "en" }));
    });
  });

  it("leaves a language the user picked in the form alone", async () => {
    // Account language th, page th: the user picks en (dirty), then the header
    // switches the page to en. The default would become en and clear the dirt
    // if the guard were missing; the pick must stay en and still be unsaved.
    const view = renderForm({ ...USER, language: "th" }, "th");
    await userEvent.click(screen.getByTestId("profile-language-en"));
    view.rerender(
      <NextIntlClientProvider locale="en" messages={en}>
        <ProfileForm user={{ ...USER, language: "th" }} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByTestId("profile-language-en")).toHaveProperty("checked", true);
    expect(screen.getByRole("button", { name: "Save" })).toHaveProperty("disabled", false);
  });
});
