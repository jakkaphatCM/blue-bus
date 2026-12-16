// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, describe, expect, it, vi } from "vitest";
import en from "../../messages/en.json";
import { LogoutButton } from "@/features/auth";
import { UserMenu } from "./user-menu";

vi.mock("next/navigation", () => ({ usePathname: () => "/staff/profile" }));
vi.mock("next-auth/react", () => ({ signOut: vi.fn() }));

afterEach(cleanup);

function renderMenu() {
  return render(
    <NextIntlClientProvider locale="en" messages={en}>
      <UserMenu
        name="Pim"
        email="pim@example.com"
        badge={<span>Staff</span>}
        logout={<LogoutButton role="menuitem" />}
        profileHref="/staff/profile"
      />
    </NextIntlClientProvider>,
  );
}

describe("UserMenu", () => {
  it("closes when the profile item is tapped on the profile page itself", async () => {
    const user = userEvent.setup();
    renderMenu();
    await user.click(screen.getByTestId("user-menu-toggle"));
    await user.click(screen.getByRole("menuitem", { name: "Profile" }));
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("offers sign-out as a menu item", async () => {
    const user = userEvent.setup();
    renderMenu();
    await user.click(screen.getByTestId("user-menu-toggle"));
    expect(screen.getByRole("menuitem", { name: "Sign out" })).toBeTruthy();
  });
});
