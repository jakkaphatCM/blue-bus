"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { cn } from "@/lib/utils";
import type { BookingTab } from "@/types/booking";

function SkeletonCard() {
  return (
    <div className="flex animate-pulse flex-col gap-2.5 rounded-card border border-line bg-surface p-4 motion-reduce:animate-none lg:px-5 lg:py-4.5">
      <div className="h-3.5 w-2/5 rounded-md bg-line" />
      <div className="h-3.5 w-[85%] rounded-md bg-line" />
      <div className="h-3.5 w-[55%] rounded-md bg-line" />
    </div>
  );
}

/** M8: two skeleton cards under the tabs. */
export function BookingListLoading() {
  const t = useTranslations("booking");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="bookings-loading"
      className="flex flex-col gap-3"
    >
      <span className="sr-only">{t("loading")}</span>
      <SkeletonCard />
      <SkeletonCard />
    </div>
  );
}

function BusIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-6.5"
    >
      <rect x="4" y="3" width="16" height="15" rx="3" />
      <path d="M4 11h16M8 18v3M16 18v3M8 14.5h.01M16 14.5h.01" />
    </svg>
  );
}

function HistoryIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-6.5"
    >
      <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
      <path d="M3 3v5h5M12 7v5l3 2" />
    </svg>
  );
}

/** M4 (upcoming, with a search link) and M5 (history). */
export function BookingListEmpty({ tab }: { tab: BookingTab }) {
  const t = useTranslations("myBookings");
  const upcoming = tab === "upcoming";
  return (
    <div
      data-testid="bookings-empty"
      className="flex flex-col items-center gap-2.5 rounded-card border border-dashed border-divider bg-surface px-5 py-9 text-center"
    >
      <span className="flex size-13 items-center justify-center rounded-full bg-brand-subtle text-brand">
        {upcoming ? <BusIcon /> : <HistoryIcon />}
      </span>
      <p className="text-[1.0625rem] font-semibold">
        {upcoming ? t("emptyUpcomingTitle") : t("emptyHistoryTitle")}
      </p>
      <p className="text-sm leading-relaxed text-muted">
        {upcoming ? t("emptyUpcomingBody") : t("emptyHistoryBody")}
      </p>
      {upcoming ? (
        <Link
          href="/"
          className={cn(buttonVariants({ intent: "primary", size: "lg" }), "mt-1.5 px-5.5")}
        >
          {t("searchTrips")}
        </Link>
      ) : null}
    </div>
  );
}

/** The list failed to load: retry, following `BookingLoadError`. */
export function BookingListError({ onRetry }: { onRetry: () => void }) {
  const t = useTranslations("booking");
  return (
    <Alert tone="error" data-testid="bookings-error" className="items-center">
      <span className="flex flex-wrap items-center justify-between gap-3">
        <span>{t("loadError")}</span>
        <Button intent="outline" size="sm" onClick={onRetry}>
          {t("retry")}
        </Button>
      </span>
    </Alert>
  );
}
