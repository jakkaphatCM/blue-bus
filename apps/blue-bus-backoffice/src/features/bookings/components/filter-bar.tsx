"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Dropdown } from "@/components/dropdown";
import { formatDayWithYear, type Locale } from "@/lib/format-date";
import { BOOKING_STATUSES, PAYMENT_STATUSES, type TripRef } from "../types";
import { activeFilterCount, FILTERS_OFF, type BookingFilters } from "../utils/filters";
import { BOOKING_STATUS_KEY, PAYMENT_STATUS_KEY } from "../utils/labels";
import { DateRangeField } from "./date-range-field";
import { useFilterOptions } from "./filter-options";
import { FilterSheet } from "./filter-sheet";
import { SearchBox } from "./search-box";
import { tripFilterLabel, TripFilterPicker } from "./trip-filter-picker";

export interface FilterBarProps {
  filters: BookingFilters;
  /** YYYY-MM-DD, Asia/Bangkok. */
  today: string;
  /** The chosen trip, when known, so the trip filter can name it. */
  selectedTrip: TripRef | null;
  /**
   * What changed (the page builds the next filters on the latest request,
   * which may be ahead of `filters`); `trip` is set when a trip was just picked.
   */
  onChange: (change: Partial<BookingFilters>, trip?: TripRef | null) => void;
}

interface FilterChip {
  key: "status" | "payment" | "trip" | "dates";
  label: string;
  /** What removing the chip turns off. */
  remove: Partial<BookingFilters>;
}

function FilterIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4.5 flex-none"
    >
      <path d="M4 6h16M7 12h10M10 18h4" />
    </svg>
  );
}

function Chip({
  label,
  removeLabel,
  testId,
  onRemove,
}: {
  label: string;
  removeLabel: string;
  testId: string;
  onRemove: () => void;
}) {
  return (
    <button
      type="button"
      data-testid={testId}
      aria-label={removeLabel}
      onClick={onRemove}
      className="inline-flex min-h-8 max-w-full items-center gap-2 rounded-full bg-brand-subtle py-1 pr-1.5 pl-3 text-caption font-semibold text-brand-subtle-foreground hover:bg-brand-subtle/70 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
    >
      <span className="truncate">{label}</span>
      <span
        aria-hidden="true"
        className="flex size-5.5 flex-none items-center justify-center rounded-full bg-surface text-xs"
      >
        ✕
      </span>
    </button>
  );
}

/**
 * L1 (from lg): the search and every filter always in view, with
 * "ล้างตัวกรอง" once a filter is set. Below lg (L-m): the search, a
 * "ตัวกรอง" button with the count that opens the sheet (LF), and the set
 * filters as removable chips.
 */
export function FilterBar({ filters, today, selectedTrip, onChange }: FilterBarProps) {
  const t = useTranslations("bookings");
  const tf = useTranslations("bookings.filters");
  const locale = useLocale() as Locale;
  const options = useFilterOptions();
  const statusLabel = useId();
  const paymentLabel = useId();
  const tripLabel = useId();
  const dateLabel = useId();
  const [sheetOpen, setSheetOpen] = useState(false);
  const count = activeFilterCount(filters);
  const set = (change: Partial<BookingFilters>, trip?: TripRef | null) => {
    onChange(change, trip);
  };
  const field = "flex flex-col gap-1.5 max-lg:hidden";
  const fieldLabel = "text-sm font-medium";

  const tripText =
    selectedTrip?.id === filters.tripId
      ? tripFilterLabel(selectedTrip, locale)
      : tf("selectedTrip");
  const dateText =
    filters.from && filters.to
      ? `${formatDayWithYear(filters.from, locale)} – ${formatDayWithYear(filters.to, locale)}`
      : filters.from
        ? `${tf("from")} ${formatDayWithYear(filters.from, locale)}`
        : filters.to
          ? `${tf("to")} ${formatDayWithYear(filters.to, locale)}`
          : "";
  const chips: FilterChip[] = [];
  if (filters.status) {
    chips.push({
      key: "status",
      label: t(BOOKING_STATUS_KEY[filters.status]),
      remove: { status: null },
    });
  }
  if (filters.paymentStatus) {
    chips.push({
      key: "payment",
      label: tf("paymentChip", { status: t(PAYMENT_STATUS_KEY[filters.paymentStatus]) }),
      remove: { paymentStatus: null },
    });
  }
  if (filters.tripId) {
    chips.push({
      key: "trip",
      label: tf("tripChip", { trip: tripText }),
      remove: { tripId: null },
    });
  }
  if (dateText !== "")
    chips.push({ key: "dates", label: dateText, remove: { from: null, to: null } });

  return (
    <div role="group" aria-label={tf("label")} className="flex flex-col gap-3">
      <div className="flex flex-wrap items-end gap-3">
        <SearchBox
          value={filters.q}
          onSearch={(q) => {
            set({ q });
          }}
          className="min-w-0 flex-1 lg:min-w-64"
        />
        <div className={field}>
          <span id={statusLabel} className={fieldLabel}>
            {tf("status")}
          </span>
          <Dropdown
            aria-labelledby={statusLabel}
            data-testid="booking-filter-status"
            value={filters.status ?? ""}
            options={options.status}
            onChange={(v) => {
              set({ status: BOOKING_STATUSES.find((s) => s === v) ?? null });
            }}
            wrapperClassName="w-40"
            className="h-11 text-sm text-ink-soft"
          />
        </div>
        <div className={field}>
          <span id={paymentLabel} className={fieldLabel}>
            {tf("paymentStatus")}
          </span>
          <Dropdown
            aria-labelledby={paymentLabel}
            data-testid="booking-filter-payment"
            value={filters.paymentStatus ?? ""}
            options={options.payment}
            onChange={(v) => {
              set({ paymentStatus: PAYMENT_STATUSES.find((s) => s === v) ?? null });
            }}
            wrapperClassName="w-44"
            className="h-11 text-sm text-ink-soft"
          />
        </div>
        <div className={field}>
          <span id={tripLabel} className={fieldLabel}>
            {tf("trip")}
          </span>
          <TripFilterPicker
            value={filters.tripId}
            selected={selectedTrip}
            defaultDate={filters.from ?? today}
            today={today}
            labelId={tripLabel}
            testId="booking-filter-trip"
            className="w-48 xl:w-60"
            onChange={(trip) => {
              set({ tripId: trip?.id ?? null }, trip);
            }}
          />
        </div>
        <div className={field}>
          <span id={dateLabel} className={fieldLabel}>
            {tf("travelDate")}
          </span>
          <DateRangeField
            from={filters.from}
            to={filters.to}
            today={today}
            labelId={dateLabel}
            layout="bar"
            testIdPrefix="booking-filter-date"
            onChange={(range) => {
              set(range);
            }}
          />
        </div>
        {count > 0 ? (
          <button
            type="button"
            data-testid="booking-filters-clear"
            onClick={() => {
              set(FILTERS_OFF);
            }}
            className="inline-flex h-11 items-center rounded-field px-1 text-sm font-semibold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand max-lg:hidden"
          >
            {tf("clear")}
          </button>
        ) : null}
        <button
          type="button"
          aria-haspopup="dialog"
          data-testid="booking-filter-button"
          onClick={() => {
            setSheetOpen(true);
          }}
          className="inline-flex h-11 flex-none items-center gap-2 rounded-field border border-line-strong bg-surface px-3.5 text-sm font-semibold text-ink hover:bg-page focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:hidden"
        >
          <FilterIcon />
          {tf("button")}
          {count > 0 ? (
            <span
              data-testid="booking-filter-count"
              className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-brand px-1.5 text-xs text-brand-foreground tabular-nums"
            >
              {count}
            </span>
          ) : null}
        </button>
      </div>
      {chips.length > 0 ? (
        <ul className="flex flex-wrap items-center gap-2 lg:hidden">
          {chips.map((chip) => (
            <li key={chip.key} className="max-w-full">
              <Chip
                label={chip.label}
                removeLabel={tf("removeChip", { label: chip.label })}
                testId={`booking-chip-${chip.key}`}
                onRemove={() => {
                  set(chip.remove);
                }}
              />
            </li>
          ))}
        </ul>
      ) : null}
      {sheetOpen ? (
        <FilterSheet
          filters={filters}
          today={today}
          selectedTrip={selectedTrip}
          onClose={() => {
            setSheetOpen(false);
          }}
          onApply={(change, trip) => {
            setSheetOpen(false);
            onChange(change, trip);
          }}
        />
      ) : null}
    </div>
  );
}
