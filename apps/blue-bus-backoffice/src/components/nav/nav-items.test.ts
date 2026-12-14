import { describe, expect, it } from "vitest";
import { createAbilityFor } from "@/lib/casl";
import { NAV_ICON_KEYS } from "./nav-icons";
import { isActiveNavItem, NAV_ITEMS, visibleNavItems, type NavItem } from "./nav-items";

describe("visibleNavItems", () => {
  it("admin sees only admin modules that exist", () => {
    const items = visibleNavItems(createAbilityFor({ role: "admin" }));
    expect(items.map((i) => i.href)).toEqual([
      "/admin",
      "/admin/buses",
      "/admin/routes",
      "/admin/stations",
      "/admin/schedules",
      "/admin/trips",
      "/admin/bookings",
      "/admin/cancellations",
      "/admin/staff",
    ]);
  });

  it("admin sees the timetable and the trips, staff sees neither", () => {
    const admin = visibleNavItems(createAbilityFor({ role: "admin" })).map((i) => i.labelKey);
    expect(admin).toContain("nav.Schedule");
    expect(admin).toContain("nav.Trip");
    const staff = visibleNavItems(createAbilityFor({ role: "staff" })).map((i) => i.labelKey);
    expect(staff).not.toContain("nav.Schedule");
    expect(staff).not.toContain("nav.Trip");
  });

  it("admin sees the routes and the stations, staff sees neither", () => {
    const admin = visibleNavItems(createAbilityFor({ role: "admin" }));
    expect(admin.find((i) => i.subject === "Route")?.href).toBe("/admin/routes");
    expect(admin.find((i) => i.subject === "Station")?.href).toBe("/admin/stations");
    const staff = visibleNavItems(createAbilityFor({ role: "staff" })).map((i) => i.subject);
    expect(staff).not.toContain("Route");
    expect(staff).not.toContain("Station");
  });

  it("admin sees the buses, staff does not", () => {
    const admin = visibleNavItems(createAbilityFor({ role: "admin" }));
    expect(admin.find((i) => i.subject === "Bus")?.href).toBe("/admin/buses");
    const staff = visibleNavItems(createAbilityFor({ role: "staff" })).map((i) => i.subject);
    expect(staff).not.toContain("Bus");
  });

  it("admin sees the bookings, staff does not", () => {
    const admin = visibleNavItems(createAbilityFor({ role: "admin" })).map((i) => i.labelKey);
    expect(admin).toContain("nav.Booking");
    const staff = visibleNavItems(createAbilityFor({ role: "staff" })).map((i) => i.labelKey);
    expect(staff).not.toContain("nav.Booking");
  });

  it("the timetable comes before the trips", () => {
    const subjects = NAV_ITEMS.map((i) => i.subject);
    expect(subjects.indexOf("Schedule")).toBeLessThan(subjects.indexOf("Trip"));
  });

  it("staff sees only staff modules that exist", () => {
    const items = visibleNavItems(createAbilityFor({ role: "staff" }));
    expect(items.map((i) => i.href)).toEqual(["/staff"]);
  });

  it("modules without a page are hidden", () => {
    const items: NavItem[] = [
      { subject: "Bus", icon: "bus", action: "read", labelKey: "nav.Bus", href: null },
      { subject: "Trip", icon: "trip", action: "read", labelKey: "nav.Trip", href: "/admin/trips" },
    ];
    const visible = visibleNavItems(createAbilityFor({ role: "admin" }), items);
    expect(visible.map((i) => i.subject)).toEqual(["Trip"]);
    expect(NAV_ITEMS.some((i) => i.href === null)).toBe(true);
  });
});

describe("isActiveNavItem", () => {
  const home = {
    subject: "AdminArea",
    icon: "home",
    action: "read",
    labelKey: "nav.home",
    href: "/admin",
  } as const;
  const queue = {
    subject: "CancellationRequest",
    icon: "cancellation",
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

describe("nav icons", () => {
  it("every nav item has an icon that exists", () => {
    for (const item of NAV_ITEMS) {
      expect(NAV_ICON_KEYS, item.subject).toContain(item.icon);
    }
  });
});
