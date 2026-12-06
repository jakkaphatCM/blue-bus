import type { ReactNode } from "react";
import type { NavIconKey } from "./nav-items";

function Svg({ children }: { children: ReactNode }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-[18px] flex-none"
    >
      {children}
    </svg>
  );
}

const ICONS: Record<NavIconKey, () => ReactNode> = {
  home: () => <path d="M4 11l8-7 8 7v9H4z" />,
  schedule: () => (
    <>
      <rect x="3" y="4" width="18" height="17" rx="2" />
      <path d="M3 9h18M8 2v4M16 2v4M12 13v2l1.5 1" />
    </>
  ),
  trip: () => (
    <>
      <rect x="3" y="4" width="18" height="13" rx="2" />
      <path d="M3 11h18M7 17v2M17 17v2M7 14h.01M17 14h.01" />
    </>
  ),
  bus: () => (
    <>
      <rect x="5" y="3" width="14" height="15" rx="2" />
      <path d="M5 11h14M8 15h.01M16 15h.01M7 18v3M17 18v3" />
    </>
  ),
  route: () => <path d="M12 3v18M8 21h8M5 5h11l3 3-3 3H5zM19 13H8l-3 3 3 3h11z" />,
  station: () => (
    <>
      <path d="M12 21s7-6.2 7-11a7 7 0 10-14 0c0 4.8 7 11 7 11z" />
      <circle cx="12" cy="10" r="2.5" />
    </>
  ),
  booking: () => (
    <path d="M3 8a2 2 0 012-2h14a2 2 0 012 2v2a2 2 0 000 4v2a2 2 0 01-2 2H5a2 2 0 01-2-2v-2a2 2 0 000-4zM14 6v2M14 11v2M14 16v2" />
  ),
  cancellation: () => <path d="M6 3h12v18l-3-2-3 2-3-2-3 2zM9.5 8.5l5 5M14.5 8.5l-5 5" />,
  staff: () => (
    <>
      <circle cx="9" cy="8" r="3" />
      <path d="M3 20c0-3.3 2.7-6 6-6s6 2.7 6 6M16 5.2a3 3 0 010 5.6M18 14.4c1.8.8 3 2.6 3 5.6" />
    </>
  ),
  manifest: () => (
    <>
      <rect x="6" y="4" width="12" height="17" rx="2" />
      <path d="M9 2h6v4H9zM9 11h6M9 15h6" />
    </>
  ),
  checkin: () => (
    <path d="M4 8V6a2 2 0 012-2h2M16 4h2a2 2 0 012 2v2M20 16v2a2 2 0 01-2 2h-2M8 20H6a2 2 0 01-2-2v-2M8 8h3v3H8zM13 13h3v3h-3zM13 8h3M8 13h2" />
  ),
};

export const NAV_ICON_KEYS = Object.keys(ICONS) as NavIconKey[];

export function NavIcon({ name }: { name: NavIconKey }) {
  return <Svg>{ICONS[name]()}</Svg>;
}
