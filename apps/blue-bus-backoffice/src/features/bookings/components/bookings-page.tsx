"use client";

import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { Pager } from "@/components/pager";
import { cn } from "@/lib/utils";
import { useBookings } from "../api/use-bookings";
import type { TripRef } from "../types";
import { bookingListHref, isFiltered, withFilters, type BookingFilters } from "../utils/filters";
import { pushRequest, reconcilePending, resolveBase, type PendingFilters } from "../utils/overlap";
import { BookingCard } from "./booking-card";
import { BookingsTable } from "./bookings-table";
import { EmptyState } from "./empty-state";
import { FilterBar } from "./filter-bar";

function Skeleton() {
  return (
    <div aria-hidden="true" data-testid="bookings-loading" className="flex flex-col gap-2">
      {[0, 1, 2, 3].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/**
 * /admin/bookings (L1, L-m, LF, LE): every booking, newest first, 20 a page.
 * The URL is the state: the search, the filters and the page.
 */
export function BookingsPage({ filters, today }: { filters: BookingFilters; today: string }) {
  const t = useTranslations("bookings");
  const router = useRouter();
  const query = useBookings(filters);
  // The trip last picked in the filter, so it stays named when no row shows it.
  const [picked, setPicked] = useState<TripRef | null>(null);

  const items = query.data?.items ?? [];
  const total = query.data?.pagination.total;
  const lastPage = query.data?.pagination.lastPage ?? 1;
  const page = filters.page;
  const selectedTrip: TripRef | null =
    filters.tripId === null
      ? null
      : picked?.id === filters.tripId
        ? picked
        : (items.find((i) => i.trip.id === filters.tripId)?.trip ?? null);

  // Requests sent but not yet in `filters` (the props lag the URL until the
  // navigation commits): a quick second change builds on them, not on the props.
  const pendingRef = useRef<PendingFilters | null>(null);
  const apply = (change: Partial<BookingFilters>) => {
    const { base, pending } = resolveBase(filters, pendingRef.current);
    const next = withFilters(base, change);
    pendingRef.current = pushRequest(pending, filters, next);
    router.replace(bookingListHref(next), { scroll: false });
  };
  // Drop what the URL has caught up with as soon as it does: a later Back
  // must not bring a dismissed change back through a stale request.
  useEffect(() => {
    pendingRef.current = reconcilePending(filters, pendingRef.current);
  }, [filters]);

  // A page past the end (a stale link, or the list shrank): go to the last one.
  const pastEnd =
    query.data !== undefined && !query.isPlaceholderData && page > lastPage && (total ?? 0) > 0;
  useEffect(() => {
    if (pastEnd) router.replace(bookingListHref({ ...filters, page: lastPage }), { scroll: false });
  }, [pastEnd, router, filters, lastPage]);

  return (
    <div data-testid="bookings-page" className="flex flex-1 flex-col gap-4">
      <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
      <FilterBar
        filters={filters}
        today={today}
        selectedTrip={selectedTrip}
        onChange={(change, trip) => {
          if (trip !== undefined) setPicked(trip);
          apply(change);
        }}
      />
      <div
        aria-busy={query.isFetching}
        className={cn(
          "flex flex-col gap-3 transition-opacity",
          query.isPlaceholderData && "opacity-60",
        )}
      >
        {query.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : !query.data || pastEnd ? (
          <Skeleton />
        ) : items.length === 0 ? (
          <EmptyState filtered={isFiltered(filters)} />
        ) : (
          <>
            <div className="max-md:hidden">
              <BookingsTable items={items} />
            </div>
            <ul className="flex flex-col gap-3 md:hidden" data-testid="booking-cards">
              {items.map((item) => (
                <BookingCard key={item.id} item={item} />
              ))}
            </ul>
            <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2.5 max-md:flex-col max-md:items-stretch">
              <span
                aria-live="polite"
                data-testid="bookings-count"
                className="text-sm text-muted tabular-nums"
              >
                {t("count", { count: total ?? items.length })}
              </span>
              <Pager
                page={page}
                lastPage={lastPage}
                href={(p) => bookingListHref({ ...filters, page: p })}
                testIdPrefix="bookings-pager"
                labels={{
                  nav: t("pager.label"),
                  prev: t("pager.prev"),
                  next: t("pager.next"),
                  status: t("pager.status", { page, last: lastPage }),
                  page: (n) => t("pager.page", { page: n }),
                }}
              />
            </div>
          </>
        )}
      </div>
    </div>
  );
}
