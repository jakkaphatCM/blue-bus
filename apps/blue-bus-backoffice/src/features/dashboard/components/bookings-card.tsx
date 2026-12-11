"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { type ReactNode } from "react";
import type { Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import {
  DASHBOARD_STATUSES,
  type BookingSummary,
  type DashboardStatus,
  type DateRange,
  type RangePreset,
} from "../types";
import { formatRangeDays } from "../utils/format";
import { bookingListLink } from "../utils/links";
import { DashboardCard } from "./card-states";
import { RangeControl } from "./range-control";

/** The status dots of frames A1/A2v2. */
const DOT: Record<DashboardStatus, string> = {
  pending_payment: "bg-pending",
  confirmed: "bg-brand",
  travelled: "bg-success",
  cancelled: "bg-danger-strong",
  expired: "bg-disabled",
};

const PLAIN_LINK = "text-ink no-underline hover:text-ink hover:no-underline";

/**
 * Bookings by travel date (A1: a total tile and five status tiles, 3×2; A2v2:
 * a total box and five 44px status rows). Every count links to the booking
 * list filtered the same way. While `summary` is missing, `placeholder`
 * (skeleton or error) takes the counts' place and the range control stays.
 */
export function BookingsCard({
  summary,
  range,
  preset,
  today,
  placeholder,
  stale = false,
}: {
  summary: BookingSummary | undefined;
  range: DateRange;
  preset: RangePreset;
  today: string;
  placeholder?: ReactNode;
  /** The counts are the previous range's while the new one loads. */
  stale?: boolean;
}) {
  const t = useTranslations("dashboard");
  const locale = useLocale() as Locale;
  const dates = formatRangeDays(range, locale);

  return (
    <DashboardCard
      title={t("bookings.title")}
      action={<RangeControl range={range} preset={preset} today={today} />}
      stackBelowLg
    >
      <p className="-mt-1 text-caption text-muted tabular-nums max-lg:hidden">
        {t("bookings.range", { dates })}
      </p>
      {summary ? (
        <div
          aria-busy={stale}
          className={cn(
            "flex flex-col transition-opacity lg:grid lg:grid-cols-3 lg:gap-2.5",
            stale && "opacity-60",
          )}
        >
          <Link
            href={bookingListLink(range)}
            data-testid="dashboard-count-total"
            className={cn(
              PLAIN_LINK,
              "grid grid-cols-[1fr_auto] items-center gap-x-3 rounded-xl border border-brand/30 bg-brand-subtle/50 px-3.5 py-3 hover:bg-brand-subtle max-lg:mb-1 lg:grid-cols-1 lg:content-start lg:gap-y-1",
            )}
          >
            <span className="text-caption font-normal text-muted">
              {t("bookings.total")}
              <span className="lg:hidden"> · {dates}</span>
            </span>
            <span className="col-start-1 text-[30px] leading-tight font-bold tabular-nums lg:text-title">
              {summary.total}
            </span>
            <span className="col-start-2 row-span-2 row-start-1 text-sm font-semibold text-brand lg:col-start-1 lg:row-span-1 lg:row-start-3 lg:text-xs">
              {t("bookings.viewList")}
            </span>
          </Link>
          {DASHBOARD_STATUSES.map((status) => {
            const count = summary.byStatus[status];
            return (
              <Link
                key={status}
                href={bookingListLink(range, status)}
                data-testid={`dashboard-count-${status}`}
                className={cn(
                  PLAIN_LINK,
                  "flex min-h-touch items-center gap-2.5 hover:bg-surface-muted max-lg:border-b max-lg:border-line max-lg:last:border-b-0 lg:flex-wrap lg:content-start lg:gap-x-1.5 lg:gap-y-1 lg:rounded-xl lg:border lg:border-line lg:px-3.5 lg:py-3",
                )}
              >
                <span
                  aria-hidden="true"
                  className={cn("size-2 flex-none rounded-full", DOT[status])}
                />
                <span className="flex-1 text-lead font-normal lg:flex-none lg:text-caption lg:text-muted">
                  {t(`status.${status}`)}
                </span>
                <span
                  className={cn(
                    "min-w-8 text-right text-[17px] font-bold tabular-nums lg:basis-full lg:text-left lg:text-title lg:leading-tight",
                    count === 0 && "font-semibold text-disabled",
                  )}
                >
                  {count}
                </span>
                <span aria-hidden="true" className="w-3 text-right text-line-strong lg:hidden">
                  ›
                </span>
              </Link>
            );
          })}
        </div>
      ) : (
        placeholder
      )}
    </DashboardCard>
  );
}
