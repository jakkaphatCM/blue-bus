"use client";

import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";
import { formatTime } from "@/lib/format-date";
import { useBookingSummary, useDashboard } from "../api/use-dashboard";
import type { DateRange, RangePreset } from "../types";
import { oldestServerTime, rolledOverDay } from "../utils/server-day";
import { BookingsCard } from "./bookings-card";
import { CardError, CardSkeleton } from "./card-states";
import { CheckInCard } from "./check-in-card";
import { RevenueCard } from "./revenue-card";
import { UpcomingTripsCard } from "./upcoming-trips-card";

/**
 * A card's body while its query has no data: the error with a retry, else a
 * skeleton (also while a retry is in flight, so the click is seen to work).
 * `live` is false for the cards that repeat a failure another card announces.
 */
function pendingBody(
  query: { isError: boolean; isFetching: boolean; refetch: () => unknown },
  rows?: number,
  live = true,
) {
  return query.isError && !query.isFetching ? (
    <CardError
      live={live}
      onRetry={() => {
        void query.refetch();
      }}
    />
  ) : (
    <CardSkeleton rows={rows} />
  );
}

/**
 * /admin (frames A1, A2v2). The cards take their desktop shape from `lg`; the
 * page splits into two columns (bookings and next trips, then a 320px aside
 * with revenue and check-in) from `xl`, because beside the 248px sidebar a
 * 1024px window leaves the left column too narrow for the tiles and the trip
 * table. From `lg` to below `xl` the page is one column with revenue and
 * check-in side by side under the bookings card; below `lg` one column in the
 * order bookings, revenue, check-in, trips. That is the DOM order at every
 * width, so the reading order matches. The two requests load and fail
 * independently.
 */
export function DashboardPage({
  range,
  preset,
  today,
}: {
  range: DateRange;
  preset: RangePreset;
  today: string;
}) {
  const t = useTranslations("dashboard");
  const summary = useBookingSummary(range);
  const figures = useDashboard();
  const router = useRouter();
  const refreshedFor = useRef<string | null>(null);
  const summaryTime = summary.data?.serverTime;
  const figuresTime = figures.data?.serverTime;
  // The older of the two, so a card that failed to refresh never looks fresh.
  const updated = oldestServerTime(summaryTime, figuresTime);

  // A tab left open past Bangkok midnight: the route's `today` is stale, so
  // ask the server to render again (once per new day).
  useEffect(() => {
    const day = rolledOverDay(today, [summaryTime, figuresTime]);
    if (day !== null && refreshedFor.current !== day) {
      refreshedFor.current = day;
      router.refresh();
    }
  }, [today, summaryTime, figuresTime, router]);

  return (
    <div data-testid="dashboard-page" className="flex flex-1 flex-col gap-3.5 lg:gap-5">
      <div className="flex items-baseline justify-between gap-3 lg:flex-col lg:items-start lg:gap-1">
        <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
        {updated !== undefined ? (
          <p className="text-xs text-faint tabular-nums lg:text-sm lg:text-muted">
            {t("updatedAt", { time: formatTime(updated) })}
          </p>
        ) : null}
      </div>
      <div className="grid items-start gap-3.5 lg:gap-5 xl:grid-cols-[minmax(0,1fr)_320px]">
        <div className="min-w-0 xl:col-start-1 xl:row-start-1">
          <BookingsCard
            summary={summary.data}
            range={range}
            preset={preset}
            today={today}
            placeholder={pendingBody(summary, 4)}
            stale={summary.isPlaceholderData}
          />
        </div>
        <div className="flex flex-col gap-3.5 lg:grid lg:grid-cols-2 lg:gap-5 xl:col-start-2 xl:row-span-2 xl:row-start-1 xl:flex xl:flex-col">
          <RevenueCard revenue={figures.data?.revenue} placeholder={pendingBody(figures)} />
          <CheckInCard
            checkInToday={figures.data?.checkInToday}
            placeholder={pendingBody(figures, undefined, false)}
          />
        </div>
        <div className="min-w-0 xl:col-start-1 xl:row-start-2">
          <UpcomingTripsCard
            trips={figures.data?.upcomingTrips}
            serverTime={figures.data?.serverTime}
            placeholder={pendingBody(figures, 5, false)}
          />
        </div>
      </div>
    </div>
  );
}
