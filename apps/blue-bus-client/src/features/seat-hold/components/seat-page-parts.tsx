"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { buttonVariants } from "@/components/button";
import { LegChip, type LegTone } from "@/components/leg-chip";
import { TripStops } from "@/components/trip-stops";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { dayOffset, formatClock, formatTripDate } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { SeatMap as SeatMapData } from "../types";
import { BusGallery } from "./bus-gallery";
import { MAX_SEATS_PER_BOOKING } from "../utils/selection";

export function money(amount: string): string {
  return formatCurrency(Number(amount));
}

function ChevronLeft({ className }: { className: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M15 18l-6-6 6-6" />
    </svg>
  );
}

/** Mobile: the page's own title bar under the site header. */
export function MobileTitleBar({ href }: { href: string }) {
  const t = useTranslations("seats");
  return (
    <div className="flex h-header flex-none items-center gap-1 border-b border-line bg-surface pr-3 pl-1 lg:hidden">
      <Link
        href={href}
        aria-label={t("back")}
        className="flex size-touch items-center justify-center text-ink hover:text-ink"
      >
        <ChevronLeft className="size-5.5" />
      </Link>
      <h1 className="text-lg font-bold">{t("title")}</h1>
      <span className="ml-auto text-caption text-muted">
        {t("maxHint", { max: MAX_SEATS_PER_BOOKING })}
      </span>
    </div>
  );
}

/**
 * Desktop: back button, title and the per-booking cap above the board.
 * `hint` replaces the cap line (a round trip also names the return rule).
 */
export function DesktopHeading({ href, hint }: { href: string; hint?: string }) {
  const t = useTranslations("seats");
  return (
    <div className="hidden items-center gap-3 lg:flex">
      <Link
        href={href}
        aria-label={t("back")}
        className="flex size-touch items-center justify-center rounded-field border border-divider bg-surface text-ink hover:text-ink"
      >
        <ChevronLeft className="size-5" />
      </Link>
      <div className="flex flex-col">
        <h1 className="text-2xl font-bold">{t("title")}</h1>
        <span className="text-sm text-muted">
          {hint ?? t("maxHint", { max: MAX_SEATS_PER_BOOKING })}
        </span>
      </div>
    </div>
  );
}

function BusTypeBadge({ map }: { map: SeatMapData }) {
  const tType = useTranslations("common.busType");
  return (
    <span
      className={cn(
        "rounded-full px-2 py-0.5 text-xs font-semibold",
        map.trip.busType === "vip"
          ? "bg-navy text-navy-foreground"
          : "bg-brand-subtle text-brand-subtle-foreground",
      )}
    >
      {tType(map.trip.busType)}
    </span>
  );
}

/**
 * Mobile trip card: times, price per seat, route, date and bus, then the
 * a strip of bus photos (if any), then the boarding stop (the drop-off waits
 * for the desktop aside: the seat map must come into view fast). A round trip's leg starts with its chip (`leg`).
 */
export function TripInfoCard({
  map,
  leg,
}: {
  map: SeatMapData;
  leg?: { label: string; tone: LegTone };
}) {
  const t = useTranslations("seats");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const { trip } = map;
  const days = dayOffset(trip.departureAt, trip.arrivalAt);
  return (
    <section
      aria-label={t("tripInfo")}
      className="flex flex-col gap-1 rounded-card border border-line bg-surface px-3.5 py-3 lg:hidden"
    >
      <div className="flex items-baseline justify-between gap-2">
        <span className="text-base font-bold tabular-nums">
          {leg ? (
            <>
              <LegChip tone={leg.tone}>{leg.label}</LegChip>{" "}
            </>
          ) : null}
          {formatClock(trip.departureAt, locale)} → {formatClock(trip.arrivalAt, locale)}
          {days > 0 ? (
            <span className="ml-1 text-xs font-medium text-muted">{t("nextDay", { days })}</span>
          ) : null}
        </span>
        <span className="text-sm font-semibold text-brand-subtle-foreground">
          {money(trip.price)} <span className="font-normal text-muted">{t("perSeat")}</span>
        </span>
      </div>
      <span className="text-sm">
        {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
      </span>
      <span className="text-caption text-muted">
        {formatTripDate(trip.departureAt, locale)} ·{" "}
        {t("busSeats", { type: tType(trip.busType), capacity: trip.capacity })}
      </span>
      <BusGallery images={map.busImages} variant="strip" />
      <TripStops
        origin={trip.origin}
        destination={trip.destination}
        variant="boarding"
        className="mt-2"
      />
    </section>
  );
}

/** Desktop trip card in the aside: bus photos (if any), route, departure, arrival, bus, both stops. */
export function TripDetails({ map }: { map: SeatMapData }) {
  const t = useTranslations("seats");
  const locale = useTimeLocale();
  const { trip } = map;
  const left = map.seats.filter((s) => s.status === "available").length;
  const when = (iso: string) => `${formatTripDate(iso, locale)} · ${formatClock(iso, locale)}`;
  return (
    <section
      aria-label={t("tripInfo")}
      className="hidden flex-col gap-2.5 rounded-card border border-line bg-surface px-5 py-4 lg:flex"
    >
      <BusGallery images={map.busImages} variant="aside" />
      <div className="flex items-start gap-2.5">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-5.5 mt-0.5 flex-none text-brand"
        >
          <rect x="4" y="3" width="16" height="14" rx="3" />
          <path d="M4 11h16" />
          <circle cx="8" cy="20" r="1.5" />
          <circle cx="16" cy="20" r="1.5" />
        </svg>
        <span className="text-[1.0625rem] leading-snug font-semibold">
          {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
        </span>
      </div>
      <div className="h-px bg-line" />
      <dl className="grid grid-cols-[6rem_1fr] gap-y-1.5 text-sm">
        <dt className="text-muted">{t("depart")}</dt>
        <dd className="text-right tabular-nums">{when(trip.departureAt)}</dd>
        <dt className="text-muted">{t("arrive")}</dt>
        <dd className="text-right tabular-nums">{when(trip.arrivalAt)}</dd>
        <dt className="text-muted">{t("bus")}</dt>
        <dd className="text-right">
          <BusTypeBadge map={map} /> {t("busDetail", { capacity: trip.capacity, left })}
        </dd>
      </dl>
      <div className="h-px bg-line" />
      <TripStops origin={trip.origin} destination={trip.destination} variant="both" />
    </section>
  );
}

export function LoadingState() {
  const t = useTranslations("seats");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="seat-map-loading"
      className="flex flex-col gap-3"
    >
      <span className="sr-only">{t("loading")}</span>
      <div className="h-24 animate-pulse rounded-card border border-line bg-surface lg:hidden" />
      <div className="h-120 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

/** The trip is gone (404). `href` leads back: the blank search, or a round trip's outbound results. */
export function NotFoundState({ href = "/trips" }: { href?: string }) {
  const t = useTranslations("seats");
  const { formError } = useErrorText();
  return (
    <div
      data-testid="seat-map-not-found"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center"
    >
      <p className="text-base font-semibold">{formError("TRIP_NOT_FOUND")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("notFoundHint")}</p>
      <Link href={href} className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}>
        {t("backToSearch")}
      </Link>
    </div>
  );
}
