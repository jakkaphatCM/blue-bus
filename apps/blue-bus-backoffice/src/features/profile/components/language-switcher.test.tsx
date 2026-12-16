// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TextField } from "@/components/text-field";
import { useErrorText } from "../hooks/use-error-text";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import { LanguageSwitcher } from "./language-switcher";

const mutateAsync = vi.fn();
const sessionUpdate = vi.fn();
const refresh = vi.fn();
let session: unknown = { user: { id: "u1", name: "x", email: "a@b.c" } };

vi.mock("../api/profile-api", () => ({ useSetLanguage: () => ({ mutateAsync }) }));
vi.mock("next-auth/react", () => ({
  useSession: () => ({ data: session, update: sessionUpdate }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

function renderSwitcher(locale: "th" | "en" = "th") {
  return render(
    <NextIntlClientProvider locale={locale} messages={locale === "th" ? th : en}>
      <LanguageSwitcher />
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  mutateAsync.mockReset().mockResolvedValue({});
  sessionUpdate.mockReset().mockResolvedValue(null);
  refresh.mockReset();
  session = { user: { id: "u1", name: "x", email: "a@b.c" } };
  document.cookie = "bluebus-bo.locale=; max-age=0; path=/";
});
afterEach(cleanup);

describe("LanguageSwitcher", () => {
  it("shows the current language and an accessible name", () => {
    renderSwitcher();
    const button = screen.getByRole("button", { name: "เปลี่ยนภาษา" });
    expect(button.textContent).toContain("ไทย");
    expect(button.getAttribute("aria-haspopup")).toBe("menu");
  });

  it("opens a menu with the current language checked", async () => {
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    const items = screen.getAllByRole("menuitemradio");
    expect(items).toHaveLength(2);
    expect(screen.getByRole("menuitemradio", { name: "ไทย" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    expect(
      screen.getByRole("menuitemradio", { name: "English" }).getAttribute("aria-checked"),
    ).toBe("false");
  });

  it("switches to English: cookie, refresh, save and session sync", async () => {
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "English" }));
    expect(document.cookie).toContain("bluebus-bo.locale=en");
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("menu")).toBeNull();
    await waitFor(() => {
      expect(mutateAsync).toHaveBeenCalledWith("en");
      expect(sessionUpdate).toHaveBeenCalledWith({ language: "en" });
    });
  });

  it("makes no request when signed out", async () => {
    session = null;
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "English" }));
    expect(document.cookie).toContain("bluebus-bo.locale=en");
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(mutateAsync).not.toHaveBeenCalled();
    expect(sessionUpdate).not.toHaveBeenCalled();
  });

  it("keeps the switch and only warns when the save fails", async () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    mutateAsync.mockRejectedValue(new Error("boom"));
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "English" }));
    await waitFor(() => {
      expect(warn).toHaveBeenCalledWith("language save failed", expect.any(Error));
    });
    expect(document.cookie).toContain("bluebus-bo.locale=en");
    expect(screen.queryByRole("alert")).toBeNull();
    warn.mockRestore();
  });

  it("does nothing when the current language is chosen again", async () => {
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "ไทย" }));
    expect(document.cookie).not.toContain("bluebus-bo.locale");
    expect(refresh).not.toHaveBeenCalled();
    expect(mutateAsync).not.toHaveBeenCalled();
  });

  it("writes th when en then th are chosen before the refresh lands", async () => {
    renderSwitcher();
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "English" }));
    await userEvent.click(screen.getByRole("button", { name: "เปลี่ยนภาษา" }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: "ไทย" }));
    expect(document.cookie).toContain("bluebus-bo.locale=th");
    expect(refresh).toHaveBeenCalledTimes(2);
  });

  it("closes on Escape and returns focus to the button", async () => {
    renderSwitcher();
    const button = screen.getByRole("button", { name: "เปลี่ยนภาษา" });
    await userEvent.click(button);
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(button);
  });
});

function Field() {
  const { fieldError } = useErrorText({});
  return (
    <TextField id="n" field="name" label="x" error={fieldError("name", { message: "REQUIRED" })} />
  );
}

describe("form errors follow the locale", () => {
  it("re-renders a REQUIRED error in English when the provider switches", () => {
    const view = render(
      <NextIntlClientProvider locale="th" messages={th}>
        <Field />
      </NextIntlClientProvider>,
    );
    const thText = screen.getByTestId("field-error-name").textContent;
    view.rerender(
      <NextIntlClientProvider locale="en" messages={en}>
        <Field />
      </NextIntlClientProvider>,
    );
    const enText = screen.getByTestId("field-error-name").textContent;
    expect(enText).not.toBe(thText);
    expect(enText).toBe(en.fieldErrors.REQUIRED);
  });
});
