import type { Actions, AppAbility, Subjects } from "@/lib/casl";

export interface NavItem {
  subject: Subjects;
  action: Actions;
  labelKey: string;
  href: string | null;
}

// Matrix order. href is null for modules whose page is not built yet.
export const NAV_ITEMS: NavItem[] = [
  { subject: "AdminArea", action: "read", labelKey: "nav.home", href: "/admin" },
  { subject: "StaffArea", action: "read", labelKey: "nav.home", href: "/staff" },
  { subject: "Bus", action: "manage", labelKey: "nav.Bus", href: null },
  { subject: "Route", action: "manage", labelKey: "nav.Route", href: null },
  { subject: "Station", action: "manage", labelKey: "nav.Station", href: null },
  { subject: "Trip", action: "read", labelKey: "nav.Trip", href: null },
  { subject: "Booking", action: "manage", labelKey: "nav.Booking", href: null },
  {
    subject: "CancellationRequest",
    action: "manage",
    labelKey: "nav.CancellationRequest",
    href: "/admin/cancellations",
  },
  { subject: "Staff", action: "manage", labelKey: "nav.Staff", href: null },
  { subject: "Manifest", action: "read", labelKey: "nav.Manifest", href: null },
  { subject: "CheckIn", action: "manage", labelKey: "nav.CheckIn", href: null },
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
