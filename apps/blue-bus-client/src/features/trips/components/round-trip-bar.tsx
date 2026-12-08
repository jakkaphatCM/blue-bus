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

/** Per-seat total of both legs and the way on to the seat page. Fixed to the bottom on mobile, a card on desktop. */
export function RoundTripBar({ outbound, ret }: RoundTripBarProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const total = fromSatang(toSatang(outbound.price) + toSatang(ret.price));
  const leg = (trip: TripSummary, label: string) => (
    <li className="flex justify-between gap-3">
      <span>
        {label} {formatTripDay(trip.departureAt, locale)} {formatClock(trip.departureAt, locale)} →{" "}
        {formatClock(trip.arrivalAt, locale)}
      </span>
      <span className="tabular-nums">{formatCurrency(Number(trip.price))}</span>
    </li>
  );
  return (
    <aside
      aria-label={t("barSummary")}
      data-testid="round-trip-bar"
      className="fixed inset-x-0 bottom-0 z-20 flex items-center justify-between gap-3 border-t border-line bg-surface px-4 py-3 shadow-bar lg:sticky lg:top-4 lg:self-start lg:flex-col lg:items-stretch lg:gap-3 lg:rounded-card lg:border lg:px-5 lg:py-4 lg:shadow-none"
    >
      <div className="flex min-w-0 flex-col gap-0.5 lg:gap-3">
        <b className="hidden text-base lg:block">{t("barSummary")}</b>
        <ul className="hidden flex-col gap-1 text-sm lg:flex">
          {leg(outbound, t("outboundHeading"))}
          {leg(ret, t("returnHeading"))}
        </ul>
        <span className="text-caption text-muted lg:hidden">
          {t("barOut", { price: formatCurrency(Number(outbound.price)) })} +{" "}
          {t("barBack", { price: formatCurrency(Number(ret.price)) })}
        </span>
        <span className="text-lg font-bold text-brand-subtle-foreground tabular-nums lg:hidden">
          {t("barTotal", { total: formatCurrency(Number(total)) })}
        </span>
        <span className="hidden items-baseline justify-between border-t border-line pt-3 lg:flex">
          <span className="font-semibold">{t("barTotalLabel")}</span>
          <span className="text-xl font-bold tabular-nums">{formatCurrency(Number(total))}</span>
        </span>
      </div>
      <Link
        href={seatsHrefForLegs([outbound.id, ret.id])}
        data-testid="round-trip-continue"
        className="flex h-11 shrink-0 items-center justify-center rounded-field bg-brand px-5 text-lead font-semibold text-brand-foreground no-underline hover:bg-brand-hover hover:text-brand-foreground hover:no-underline"
      >
        {t("selectSeats")}
      </Link>
      <p className="hidden text-caption text-muted lg:block">{t("barPassengers")}</p>
    </aside>
  );
}
