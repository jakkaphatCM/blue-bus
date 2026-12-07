"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { DatePicker } from "@/components/date-picker";
import { Dropdown, type DropdownOption } from "@/components/dropdown";
import { formatTripDate, type Locale } from "@/lib/format-date";
import type { AdminRoute, TripStatus } from "../types";
import {
  changeFilters,
  dayInstant,
  originProvinces,
  routeOptions,
  routesOfProvince,
  shiftDate,
  tripListHref,
  type TripListQuery,
} from "../utils/trip-list";

function CalendarIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4 flex-none text-brand"
    >
      <rect x="3" y="5" width="18" height="16" rx="2" />
      <path d="M3 10h18M8 3v4M16 3v4" />
    </svg>
  );
}

const STATUSES: readonly TripStatus[] = ["scheduled", "departed", "completed", "cancelled"];

function FilterDropdown({
  label,
  value,
  options,
  onChange,
  testId,
  wrapperClassName,
}: {
  wrapperClassName?: string;
  label: string;
  value: string;
  options: DropdownOption[];
  onChange: (value: string) => void;
  testId: string;
}) {
  return (
    <Dropdown
      aria-label={label}
      data-testid={testId}
      value={value}
      options={options}
      onChange={onChange}
      wrapperClassName={wrapperClassName ?? "max-md:w-full md:w-48"}
      className="h-11 text-sm text-ink-soft"
    />
  );
}

export interface TripFiltersProps {
  query: TripListQuery;
  today: string;
  /** Null while the routes load: the province and route filters wait. */
  routes: AdminRoute[] | undefined;
  count: number | undefined;
  onChange: (query: TripListQuery) => void;
  onProvince: (province: string | undefined) => void;
}

/**
 * The date stepper (‹ date ›, "วันนี้" chip or link) and the province, route
 * and status selects. The stepper is made of links; the selects replace the URL.
 */
export function TripFilters({
  query,
  today,
  routes,
  count,
  onChange,
  onProvince,
}: TripFiltersProps) {
  const t = useTranslations("trips.list");
  const locale = useLocale() as Locale;
  const known = routes ?? [];
  const provinces = originProvinces(known);
  const arrow =
    "flex min-h-touch w-11 items-center justify-center text-xl font-semibold text-brand no-underline hover:bg-brand-subtle hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand max-md:w-12";
  return (
    <div
      role="group"
      aria-label={t("filters.label")}
      className="flex flex-wrap items-center gap-2.5 max-md:flex-col max-md:items-stretch"
    >
      <div
        className="inline-flex items-stretch overflow-hidden rounded-field border border-line-strong bg-surface max-md:w-full"
        data-testid="trip-date-stepper"
      >
        <Link
          href={tripListHref(changeFilters(query, { date: shiftDate(query.date, -1) }))}
          aria-label={t("date.prev")}
          className={arrow}
          data-testid="trip-date-prev"
        >
          <span aria-hidden="true">‹</span>
        </Link>
        <div className="flex flex-1 items-center gap-1 border-x border-line pr-2">
          <DatePicker
            data-testid="trip-date"
            value={query.date}
            today={today}
            locale={locale}
            onChange={(date) => {
              onChange(changeFilters(query, { date }));
            }}
            labels={{
              dialog: t("date.pick"),
              prevMonth: t("date.prevMonth"),
              nextMonth: t("date.nextMonth"),
              today: t("date.today"),
            }}
            wrapperClassName="flex-1 self-stretch"
            triggerClassName="flex flex-1 items-center justify-center gap-2 px-3.5 text-sm font-semibold whitespace-nowrap tabular-nums hover:bg-brand-subtle/60 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand aria-expanded:bg-brand-subtle/60"
          >
            <CalendarIcon />
            <span aria-live="polite">
              <span className="sr-only">{t("date.label")}: </span>
              {formatTripDate(dayInstant(query.date), locale)}
            </span>
            {query.date === today ? (
              <span className="rounded-full bg-brand-subtle px-2 py-px text-xs font-semibold text-brand-subtle-foreground">
                {t("date.today")}
              </span>
            ) : null}
          </DatePicker>
          {query.date !== today ? (
            <Link
              href={tripListHref(changeFilters(query, { date: today }))}
              data-testid="trip-date-today"
              className="flex items-center rounded-full border border-brand/30 px-2 py-px text-xs font-semibold whitespace-nowrap text-brand hover:bg-brand-subtle max-lg:min-h-touch max-lg:px-3"
            >
              {t("date.goToday")}
            </Link>
          ) : null}
        </div>
        <Link
          href={tripListHref(changeFilters(query, { date: shiftDate(query.date, 1) }))}
          aria-label={t("date.next")}
          className={arrow}
          data-testid="trip-date-next"
        >
          <span aria-hidden="true">›</span>
        </Link>
      </div>
      <FilterDropdown
        label={t("filters.province")}
        testId="trip-filter-province"
        value={query.province ?? ""}
        onChange={(v) => {
          onProvince(v === "" ? undefined : v);
        }}
        options={[
          { value: "", label: t("filters.allProvinces") },
          // A province from the URL stays visible while the routes load.
          ...(query.province && !provinces.includes(query.province) ? [query.province] : [])
            .concat(provinces)
            .map((p) => ({ value: p, label: p })),
        ]}
      />
      <FilterDropdown
        label={t("filters.route")}
        testId="trip-filter-route"
        wrapperClassName="max-md:w-full md:min-w-56 md:max-w-md md:flex-1"
        value={query.routeId ?? ""}
        onChange={(v) => {
          onChange(changeFilters(query, { routeId: v === "" ? undefined : v }));
        }}
        options={[
          { value: "", label: t("filters.allRoutes") },
          ...routeOptions(routesOfProvince(known, query.province), locale, (route) =>
            t("filters.routeInactive", { route }),
          ),
        ]}
      />
      <FilterDropdown
        label={t("filters.status")}
        testId="trip-filter-status"
        value={query.status ?? ""}
        onChange={(v) => {
          onChange(changeFilters(query, { status: STATUSES.find((s) => s === v) }));
        }}
        options={[
          { value: "", label: t("filters.allStatuses") },
          ...STATUSES.map((s) => ({ value: s, label: t(`status.${s}`) })),
        ]}
      />
      {count !== undefined ? (
        <span data-testid="trip-count" aria-live="polite" className="text-sm text-muted md:ml-auto">
          {t("count", { count })}
        </span>
      ) : null}
    </div>
  );
}
