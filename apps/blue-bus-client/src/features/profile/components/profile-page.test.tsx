// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { AuthUser } from "@/features/auth/server";
import th from "../../../../messages/th.json";
import { ProfilePage } from "./profile-page";

const refetch = vi.fn();
let meState: { data?: AuthUser; isError: boolean } = { isError: false };

vi.mock("../api/profile-api", () => ({ useMe: () => ({ ...meState, refetch }) }));
vi.mock("./profile-form", () => ({ ProfileForm: () => <div data-testid="profile-form" /> }));
vi.mock("./password-card", () => ({ PasswordCard: () => <div data-testid="password-card" /> }));

const USER: AuthUser = {
  id: "u1",
  name: "สมชาย",
  email: "s@example.com",
  role: "customer",
  hasPassword: true,
  phone: null,
  language: "th",
};

function renderPage() {
  return render(
    <NextIntlClientProvider locale="th" messages={th}>
      <ProfilePage />
    </NextIntlClientProvider>,
  );
}

afterEach(() => {
  cleanup();
  meState = { isError: false };
  refetch.mockReset();
});

describe("ProfilePage", () => {
  it("shows the title and a loading state while /me loads", () => {
    renderPage();
    expect(screen.getByRole("heading", { level: 1, name: "บัญชีของฉัน" })).toBeTruthy();
    expect(screen.getByTestId("profile-loading")).toBeTruthy();
    expect(screen.queryByTestId("profile-form")).toBeNull();
  });

  it("shows both cards once loaded", () => {
    meState = { data: USER, isError: false };
    renderPage();
    expect(screen.getByTestId("profile-form")).toBeTruthy();
    expect(screen.getByTestId("password-card")).toBeTruthy();
  });

  it("offers a retry when /me fails", async () => {
    meState = { isError: true };
    renderPage();
    await userEvent.click(screen.getByRole("button", { name: "ลองอีกครั้ง" }));
    expect(refetch).toHaveBeenCalledTimes(1);
    expect(screen.queryByTestId("profile-form")).toBeNull();
  });
});
