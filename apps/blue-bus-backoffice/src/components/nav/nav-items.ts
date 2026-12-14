import type { Actions, AppAbility, Subjects } from "@/lib/casl";

export type NavIconKey =
  | "home"
  | "schedule"
  | "trip"
  | "bus"
  | "route"
  | "station"
  | "booking"
  | "cancellation"
  | "staff"
  | "manifest"
  | "checkin";

export interface NavItem {
  subject: Subjects;
  icon: NavIconKey;
  action: Actions;
  labelKey: string;
  href: string | null;
}

// Matrix order. href is null for modules whose page is not built yet.
export const NAV_ITEMS: NavItem[] = [
  { subject: "AdminArea", icon: "home", action: "read", labelKey: "nav.home", href: "/admin" },
  { subject: "StaffArea", icon: "home", action: "read", labelKey: "nav.home", href: "/staff" },
  { subject: "Bus", icon: "bus", action: "manage", labelKey: "nav.Bus", href: "/admin/buses" },
  {
    subject: "Route",
    icon: "route",
    action: "manage",
    labelKey: "nav.Route",
    href: "/admin/routes",
  },
  {
    subject: "Station",
    icon: "station",
    action: "manage",
    labelKey: "nav.Station",
    href: "/admin/stations",
  },
  {
    subject: "Schedule",
    icon: "schedule",
    action: "manage",
    labelKey: "nav.Schedule",
    href: "/admin/schedules",
  },
  { subject: "Trip", icon: "trip", action: "manage", labelKey: "nav.Trip", href: "/admin/trips" },
  {
    subject: "Booking",
    icon: "booking",
    action: "manage",
    labelKey: "nav.Booking",
    href: "/admin/bookings",
  },
  {
    subject: "CancellationRequest",
    icon: "cancellation",
    action: "manage",
    labelKey: "nav.CancellationRequest",
    href: "/admin/cancellations",
  },
  {
    subject: "Staff",
    icon: "staff",
    action: "manage",
    labelKey: "nav.Staff",
    href: "/admin/staff",
  },
  { subject: "Manifest", icon: "manifest", action: "read", labelKey: "nav.Manifest", href: null },
  { subject: "CheckIn", icon: "checkin", action: "manage", labelKey: "nav.CheckIn", href: null },
];

export function visibleNavItems(
  ability: AppAbility,
  items: NavItem[] = NAV_ITEMS,
): (NavItem & { href: string })[] {
  return items.filter(
    (item): item is NavItem & { href: string } =>
      item.href !== null && ability.can(item.action, item.subject),
  );
}

/** The area roots: their pages are the role homes, not modules. */
export function isAreaHome(item: Pick<NavItem, "subject">): boolean {
  return item.subject === "AdminArea" || item.subject === "StaffArea";
}

/**
 * Whether `item` is the current page. A module also owns its sub-pages
 * (/admin/cancellations/<id>); an area home matches only itself, because
 * every module page sits under it.
 */
export function isActiveNavItem(item: NavItem & { href: string }, pathname: string): boolean {
  if (pathname === item.href) return true;
  return !isAreaHome(item) && pathname.startsWith(`${item.href}/`);
}
