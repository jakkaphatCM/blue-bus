import { describe, expect, it } from "vitest";
import { createAbilityFor } from "@/lib/casl";
import { NAV_ITEMS, visibleNavItems, type NavItem } from "./nav-items";

describe("visibleNavItems", () => {
  it("admin sees only admin modules that exist", () => {
    const items = visibleNavItems(createAbilityFor({ role: "admin" }));
    expect(items.map((i) => i.href)).toEqual(["/admin", "/admin/cancellations"]);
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
