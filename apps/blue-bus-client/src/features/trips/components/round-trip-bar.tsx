"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDay } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { fromSatang, toSatang } from "@/lib/money";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import type { TripSummary } from "@/types/trip";

export interface RoundTripBarProps {
  outbound: TripSummary;
  ret: TripSummary;
}

/**
 * Per-seat total of both legs and the way on to the seat page: a bar fixed to
 * the bottom at every width, so the return list keeps the same filter side bar
 * and width as the outbound list on desktop (user decision 2026-12-15).
 */
export function RoundTripBar({ outbound, ret }: RoundTripBarProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const total = fromSatang(toSatang(outbound.price) + toSatang(ret.price));
  const leg = (trip: TripSummary, label: string) => (
    <li className="flex gap-2 whitespace-nowrap">
      <span>
        {label} {formatTripDay(trip.departureAt, locale)} {formatClock(trip.departureAt, locale)} →{" "}
        {formatClock(trip.arrivalAt, locale)}
      </span>
      <span className="font-semibold text-ink tabular-nums">
        {formatCurrency(Number(trip.price))}
      </span>
    </li>
  );
  return (
    <aside
      aria-label={t("barSummary")}
      data-testid="round-trip-bar"
      className="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-surface shadow-bar"
    >
      <div className="mx-auto flex w-full items-center justify-between gap-3 px-4 py-3 lg:max-w-6xl lg:gap-6 lg:px-6 lg:py-4">
        <div className="flex min-w-0 flex-col gap-0.5 lg:flex-row lg:items-center lg:gap-6">
          <span className="text-caption text-muted lg:hidden">
            {t("barOut", { price: formatCurrency(Number(outbound.price)) })} +{" "}
            {t("barBack", { price: formatCurrency(Number(ret.price)) })}
          </span>
          <ul className="hidden gap-x-5 text-sm text-muted lg:flex lg:flex-col xl:flex-row">
            {leg(outbound, t("outboundHeading"))}
            {leg(ret, t("returnHeading"))}
          </ul>
          <span className="text-lg font-bold whitespace-nowrap text-brand-subtle-foreground tabular-nums lg:text-xl">
            {t("barTotal", { total: formatCurrency(Number(total)) })}
          </span>
        </div>
        <div className="flex shrink-0 items-center gap-4">
          <p className="hidden max-w-64 text-caption text-muted 2xl:block">{t("barPassengers")}</p>
          <Link
            href={seatsHrefForLegs([outbound.id, ret.id])}
            data-testid="round-trip-continue"
            className="flex h-11 shrink-0 items-center justify-center rounded-field bg-brand px-5 text-lead font-semibold text-brand-foreground no-underline hover:bg-brand-hover hover:text-brand-foreground hover:no-underline"
          >
            {t("selectSeats")}
          </Link>
        </div>
      </div>
    </aside>
  );
}
