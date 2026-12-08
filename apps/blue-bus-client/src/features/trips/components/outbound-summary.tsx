"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { LegChip } from "@/components/leg-chip";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { dayOffset, formatClock } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import type { TripSummary } from "@/types/trip";

export interface OutboundSummaryProps {
  trip: TripSummary;
  /** Back to step 1 (the return choice clears). */
  changeHref: string;
}

/** The chosen outbound, collapsed above the return list. */
export function OutboundSummary({ trip, changeHref }: OutboundSummaryProps) {
  const t = useTranslations("trips");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const days = dayOffset(trip.departureAt, trip.arrivalAt);
  return (
    <div
      data-testid="outbound-summary"
      className="flex items-center justify-between gap-3 rounded-card border border-line bg-surface px-4 py-3 text-sm"
    >
      <span className="flex min-w-0 flex-wrap items-center gap-x-1">
        <LegChip tone="outbound" className="px-2">
          {t("outboundHeading")}
        </LegChip>
        <span className="tabular-nums">
          {formatClock(trip.departureAt, locale)} → {formatClock(trip.arrivalAt, locale)}
          {days > 0 ? ` ${t("nextDay", { days })}` : ""}
        </span>
        <span className="text-muted">
          · {tType(trip.busType)} · {formatCurrency(Number(trip.price))}
        </span>
      </span>
      <Link href={changeHref} data-testid="outbound-change" aria-label={t("changeOutbound")}>
        {t("change")}
      </Link>
    </div>
  );
}
