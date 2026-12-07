"use client";

import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { Dropdown } from "@/components/dropdown";
import { Pager } from "@/components/pager";
import { cn } from "@/lib/utils";
import { useBuses } from "../api/use-buses";
import { useAdminRoutes } from "../api/use-schedules";
import { useTripsForDay } from "../api/use-trips";
import type { AdminTrip, BusType } from "../types";
import {
  changeFilters,
  changeProvince,
  routesOfProvince,
  PER_PAGE_OPTIONS,
  TRIPS_PER_PAGE,
  tripListHref,
  type TripListQuery,
} from "../utils/trip-list";
import { CreateTripDialog } from "./create-trip-dialog";
import { PlusIcon } from "./icons";
import { TripCard } from "./trip-card";
import { TripFilters } from "./trip-filters";
import { TripTable } from "./trip-table";

function Skeleton() {
  return (
    <div aria-hidden="true" data-testid="trips-loading" className="flex flex-col gap-2">
      {[0, 1, 2, 3].map((i) => (
        <div key={i} className="h-14 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/**
 * /admin/trips (T5, T9): one day's trips, filtered by origin province, route
 * and status; the day and the filters live in the URL. "สร้างเที่ยว" opens the
 * one-off trip dialog (T6), which jumps the list to the new trip's day and route.
 */
export function TripsPage({ query, today }: { query: TripListQuery; today: string }) {
  const t = useTranslations("trips.list");
  const perPageLabelId = useId();
  const router = useRouter();
  const routes = useAdminRoutes();
  const buses = useBuses();
  const [creating, setCreating] = useState(false);

  // A hand-edited URL can pair a route with another province: that route is ignored.
  const effective: TripListQuery =
    routes.data &&
    query.routeId &&
    !routesOfProvince(routes.data, query.province).some((r) => r.id === query.routeId)
      ? { ...query, routeId: undefined }
      : query;
  const perPage = effective.perPage ?? TRIPS_PER_PAGE;
  const trips = useTripsForDay({
    date: effective.date,
    originProvince: effective.province,
    routeId: effective.routeId,
    status: effective.status,
    page: effective.page ?? 1,
    perPage,
  });

  const go = (next: TripListQuery) => {
    router.replace(tripListHref(next));
  };
  const busTypes = new Map<string, BusType>((buses.data ?? []).map((b) => [b.plate, b.type]));
  const list: AdminTrip[] = trips.data?.items ?? [];
  const total = trips.data?.pagination.total;
  const lastPage = trips.data?.pagination.lastPage ?? 1;
  const page = effective.page ?? 1;
  const filtered = Boolean(effective.province ?? effective.routeId ?? effective.status);
  const usable = (routes.data ?? []).filter((r) => r.usable);

  // A page past the end (a stale link, or the list shrank): go to the last one.
  const pastEnd = trips.data !== undefined && page > lastPage && total !== undefined && total > 0;
  useEffect(() => {
    if (pastEnd) router.replace(tripListHref({ ...effective, page: lastPage }));
  }, [pastEnd, router, effective, lastPage]);

  return (
    <div data-testid="trips-page" className="flex flex-1 flex-col gap-4">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
        <Button
          size="md"
          data-testid="trip-create-open"
          className="max-md:min-h-11"
          disabled={!routes.data}
          onClick={() => {
            setCreating(true);
          }}
        >
          <PlusIcon />
          {t("create")}
        </Button>
      </div>
      <TripFilters
        query={effective}
        today={today}
        routes={routes.data}
        count={total}
        onChange={go}
        onProvince={(province) => {
          go(changeProvince(effective, province, routes.data ?? []));
        }}
      />
      <div
        aria-busy={trips.isFetching}
        className={cn(
          "flex flex-col gap-3 transition-opacity",
          trips.isPlaceholderData && "opacity-60",
        )}
      >
        {trips.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                onClick={() => {
                  void trips.refetch();
                }}
              >
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : !trips.data || pastEnd ? (
          <Skeleton />
        ) : list.length === 0 ? (
          <div
            data-testid="trips-empty"
            className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
          >
            {filtered
              ? t("empty.filtered")
              : effective.date === today
                ? t("empty.today")
                : t("empty.day")}
          </div>
        ) : (
          <>
            <TripTable trips={list} busTypes={busTypes} />
            <ul className="flex flex-col gap-2.5 md:hidden" data-testid="trip-cards">
              {list.map((trip) => (
                <TripCard key={trip.id} trip={trip} type={busTypes.get(trip.busPlate)} />
              ))}
            </ul>
            <div className="flex flex-wrap items-center gap-x-6 gap-y-2.5 max-md:flex-col max-md:items-stretch">
              <span data-testid="trip-range" className="text-sm text-muted tabular-nums">
                {t("range", {
                  from: (page - 1) * perPage + 1,
                  to: (page - 1) * perPage + list.length,
                  total: total ?? list.length,
                })}
              </span>
              <div className="flex items-center gap-2 text-sm text-muted">
                <span id={perPageLabelId}>{t("perPage.label")}</span>
                <Dropdown
                  aria-labelledby={perPageLabelId}
                  data-testid="trip-per-page"
                  value={String(perPage)}
                  options={PER_PAGE_OPTIONS.map((n) => ({ value: String(n), label: String(n) }))}
                  onChange={(v) => {
                    go(changeFilters(effective, { perPage: Number(v) }));
                  }}
                  wrapperClassName="w-24"
                  className="h-11 text-sm text-ink-soft"
                />
              </div>
              <div className="md:ml-auto">
                <Pager
                  page={page}
                  lastPage={lastPage}
                  href={(p) => tripListHref({ ...effective, page: p })}
                  testIdPrefix="trip-pager"
                  labels={{
                    nav: t("pager.label"),
                    prev: t("pager.prev"),
                    next: t("pager.next"),
                    status: t("pager.status", { page, last: lastPage }),
                    page: (n) => t("pager.page", { page: n }),
                  }}
                />
              </div>
            </div>
          </>
        )}
      </div>
      {creating ? (
        <CreateTripDialog
          routes={usable}
          today={today}
          defaultDate={effective.date >= today ? effective.date : today}
          defaultRouteId={effective.routeId}
          onClose={() => {
            setCreating(false);
          }}
          onCreated={(trip) => {
            setCreating(false);
            const date = new Intl.DateTimeFormat("en-CA", {
              timeZone: "Asia/Bangkok",
              year: "numeric",
              month: "2-digit",
              day: "2-digit",
            }).format(new Date(trip.departureAt));
            go({ date, province: trip.origin.province, routeId: trip.routeId });
          }}
        />
      ) : null}
    </div>
  );
}
