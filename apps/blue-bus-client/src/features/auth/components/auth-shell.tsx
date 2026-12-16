import Link from "next/link";
import { useTranslations } from "next-intl";
import { Fragment, type ReactNode } from "react";
import { BrandMark } from "@/components/brand-mark";
import { SiteHeader } from "@/components/site-header";
import { UserMenu } from "./user-menu";

const ICON_PROPS = {
  className: "size-5.5",
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  strokeLinecap: "round",
  strokeLinejoin: "round",
  "aria-hidden": true,
} as const;

function SeatIcon() {
  return (
    <svg {...ICON_PROPS}>
      <path d="M7 4h7a2 2 0 0 1 2 2v7H7a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z" />
      <path d="M4 13v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4" />
      <path d="M7 17v3M17 17v3" />
    </svg>
  );
}

function QrTicketIcon() {
  return (
    <svg {...ICON_PROPS}>
      <rect x="4" y="4" width="6" height="6" rx="1" />
      <rect x="14" y="4" width="6" height="6" rx="1" />
      <rect x="4" y="14" width="6" height="6" rx="1" />
      <path d="M14 14h2v2h-2zM18 18h2v2h-2zM14 20h1M20 14v1" />
    </svg>
  );
}

function BookingsIcon() {
  return (
    <svg {...ICON_PROPS}>
      <rect x="4" y="3" width="16" height="18" rx="2" />
      <path d="M8 8h8M8 12h8M8 16h5" />
    </svg>
  );
}

const BENEFITS = [
  { key: "seat", icon: <SeatIcon /> },
  { key: "ticket", icon: <QrTicketIcon /> },
  { key: "bookings", icon: <BookingsIcon /> },
] as const;

/**
 * Keeps each space-separated phrase on one line. Thai separates phrases with
 * spaces, but the browser's dictionary line-breaker may still split inside a
 * compound ("บัญชี|เดียว") in a large headline.
 */
function Phrases({ text }: { text: string }) {
  return text.split(" ").map((phrase, index) => (
    <Fragment key={index}>
      {index > 0 ? " " : null}
      <span className="inline-block">{phrase}</span>
    </Fragment>
  ));
}

/** Desktop-only brand panel: what the product does, no invented claims. */
function BrandPanel() {
  const t = useTranslations();
  return (
    <aside className="hidden bg-navy text-navy-foreground lg:sticky lg:top-0 lg:flex lg:h-dvh lg:w-5/12 lg:flex-none lg:flex-col lg:justify-between lg:p-12 xl:p-14">
      <Link
        href="/"
        className="flex items-center gap-2.5 self-start text-xl font-bold text-navy-foreground hover:text-navy-foreground hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-navy-accent"
      >
        <BrandMark height={40} tone="light" />
        {t("common.appName")}
      </Link>

      <div className="flex flex-col gap-8">
        {/* A <p>, not a heading: the page's h1 is the form title. */}
        <p className="text-title font-bold xl:text-display">
          <Phrases text={t("auth.shell.headline")} />
        </p>
        <ul className="flex flex-col gap-4">
          {BENEFITS.map(({ key, icon }) => (
            <li key={key} className="flex items-center gap-3.5 text-lead text-navy-muted">
              <span className="flex size-10 flex-none items-center justify-center rounded-field bg-navy-foreground/10 text-navy-accent">
                {icon}
              </span>
              {t(`auth.shell.benefits.${key}`)}
            </li>
          ))}
        </ul>
      </div>

      <p className="text-caption text-navy-faint">© {t("common.appName")}</p>
    </aside>
  );
}

/**
 * Layout for the sign-in/sign-up pages. Below lg it is the plain site header
 * over a single column. From lg it splits: the brand panel on the left, the
 * header actions and the form on the right.
 */
export function AuthShell({
  children,
  language,
}: {
  children: ReactNode;
  /** The language switcher, composed by the route layout (features cannot import each other). */
  language: ReactNode;
}) {
  return (
    <div className="flex flex-1 flex-col lg:flex-row">
      <BrandPanel />
      <div className="flex min-w-0 flex-1 flex-col">
        <SiteHeader
          split
          actions={
            <div className="flex items-center gap-1">
              {language}
              <UserMenu />
            </div>
          }
        />
        {children}
      </div>
    </div>
  );
}
