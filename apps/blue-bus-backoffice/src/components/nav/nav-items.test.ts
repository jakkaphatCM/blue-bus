import { describe, expect, it } from "vitest";
import { createAbilityFor } from "@/lib/casl";
import { isActiveNavItem, NAV_ITEMS, visibleNavItems, type NavItem } from "./nav-items";

describe("visibleNavItems", () => {
  it("admin sees only admin modules that exist", () => {
    const items = visibleNavItems(createAbilityFor({ role: "admin" }));
    expect(items.map((i) => i.href)).toEqual(["/admin", "/admin/cancellations", "/admin/staff"]);
  });

  it("staff sees only staff modules that exist", () => {
    const items = visibleNavItems(createAbilityFor({ role: "staff" }));
    expect(items.map((i) => i.href)).toEqual(["/staff"]);
  });

  it("modules without a page are hidden", () => {
    const items: NavItem[] = [
      { subject: "Bus", action: "read", labelKey: "nav.Bus", href: null },
      { subject: "Trip", action: "read", labelKey: "nav.Trip", href: "/admin/trips" },
    ];
    const visible = visibleNavItems(createAbilityFor({ role: "admin" }), items);
    expect(visible.map((i) => i.subject)).toEqual(["Trip"]);
    expect(NAV_ITEMS.some((i) => i.href === null)).toBe(true);
  });
});

describe("isActiveNavItem", () => {
  const home = {
    subject: "AdminArea",
    action: "read",
    labelKey: "nav.home",
    href: "/admin",
  } as const;
  const queue = {
    subject: "CancellationRequest",
    action: "manage",
    labelKey: "nav.CancellationRequest",
    href: "/admin/cancellations",
  } as const;

  it("marks the area home only on the home itself", () => {
    expect(isActiveNavItem(home, "/admin")).toBe(true);
    expect(isActiveNavItem(home, "/admin/cancellations")).toBe(false);
  });

  it("marks a module on its page and its sub-pages only", () => {
    expect(isActiveNavItem(queue, "/admin/cancellations")).toBe(true);
    expect(isActiveNavItem(queue, "/admin/cancellations/01JDX3M8Q5Z7K2V9W4Y6T1R0PA")).toBe(true);
    expect(isActiveNavItem(queue, "/admin/cancellations-archive")).toBe(false);
    expect(isActiveNavItem(queue, "/admin")).toBe(false);
  });
});
