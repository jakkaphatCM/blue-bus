// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const nav = vi.hoisted(() => ({ pathname: "/admin" }));
vi.mock("next/navigation", () => ({ usePathname: () => nav.pathname }));
vi.mock("next-intl", () => ({
  useTranslations: () => (key: string) => key,
}));

import { AppShell } from "./app-shell";
import { UserMenu } from "./user-menu";

afterEach(cleanup);
beforeEach(() => {
  nav.pathname = "/admin";
});

const shell = (role: "admin" | "staff") => (
  <AppShell
    user={{ name: "Somchai", email: "s@x.co", role }}
    nav={<nav />}
    logout={<button type="button">out</button>}
    menuLogout={<button type="button">menu-out</button>}
    language={<span>lang</span>}
  >
    <p>page</p>
  </AppShell>
);

describe("AppShell profile link", () => {
  it("links the admin's name to /admin/profile", () => {
    render(shell("admin"));
    const name = screen.getByTestId("user-name");
    expect(name.tagName).toBe("A");
    expect(name).toHaveProperty("textContent", "Somchai");
    expect(name.getAttribute("href")).toBe("/admin/profile");
  });
  it("links the staff's name to /staff/profile", () => {
    render(shell("staff"));
    expect(screen.getByTestId("user-name").getAttribute("href")).toBe("/staff/profile");
  });
});

describe("UserMenu profile item", () => {
  const menu = () => (
    <UserMenu
      name="Somchai"
      email="s@x.co"
      badge="b"
      logout={<button type="button">out</button>}
      profileHref="/staff/profile"
    />
  );
  it("shows a profile link above logout and closes the menu on navigation", async () => {
    const user = userEvent.setup();
    const { rerender } = render(menu());
    await user.click(screen.getByTestId("user-menu-toggle"));
    const link = screen.getByRole("menuitem", { name: "profile" });
    expect(link.getAttribute("href")).toBe("/staff/profile");
    expect(
      link.compareDocumentPosition(screen.getByText("out")) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    nav.pathname = "/staff/profile";
    rerender(menu());
    expect(screen.queryByRole("menu")).toBeNull();
  });
});
