"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { CalendarIcon, DatePicker } from "@/components/date-picker";
import { ModalDialog } from "@/components/modal-dialog";
import {
  formatDayWithYear,
  formatDepartureWithYear,
  formatTime,
  type Locale,
} from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useTripsForDay } from "../api/use-bookings";
import type { DayTrip, TripRef } from "../types";

/** "กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (บขส. 2) · ส. 12 ธ.ค. 69 · 08:30". */
export function tripFilterLabel(trip: TripRef, locale: Locale): string {
  return `${routeLabel(trip.origin, trip.destination, locale)} · ${formatDepartureWithYear(trip.departureAt, locale)}`;
}

function Chevron() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="pointer-events-none size-4 flex-none text-muted"
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

const OPTION =
  "flex w-full items-start gap-3 border-b border-line px-3.5 py-3 text-left last:border-b-0 hover:bg-page focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand aria-pressed:bg-brand-subtle";

interface TripPickerDialogProps {
  value: string | null;
  initialDate: string;
  today: string;
  onPick: (trip: DayTrip | null) => void;
  onClose: () => void;
}

/**
 * The picker: a departure day (any day, past ones too) and that day's trips.
 * The admin trips endpoint returns the whole day when no `page` is sent, so
 * a busy day is never cut short.
 */
function TripPickerDialog({ value, initialDate, today, onPick, onClose }: TripPickerDialogProps) {
  const t = useTranslations("bookings.tripPicker");
  const tDate = useTranslations("bookings.filters.date");
  const tList = useTranslations("bookings");
  const locale = useLocale() as Locale;
  const titleId = useId();
  const dateLabelId = useId();
  const closeRef = useRef<HTMLButtonElement>(null);
  const [date, setDate] = useState(initialDate);
  const trips = useTripsForDay(date);
  const list = trips.data ?? [];

  return (
    <ModalDialog
      busy={false}
      onClose={onClose}
      initialFocusRef={closeRef}
      labelledBy={titleId}
      testId="booking-trip-picker"
      className="open:flex open:flex-col max-lg:h-[92dvh] lg:w-160"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title")}
      </h2>
      <div className="flex flex-col gap-1.5">
        <span id={dateLabelId} className="text-sm font-semibold">
          {t("date")}
        </span>
        <DatePicker
          data-testid="booking-trip-picker-date"
          value={date}
          today={today}
          locale={locale}
          onChange={setDate}
          labels={{
            dialog: tDate("pick"),
            prevMonth: tDate("prevMonth"),
            nextMonth: tDate("nextMonth"),
            today: tDate("today"),
          }}
          triggerClassName="flex h-11 w-full items-center gap-2.5 rounded-field border border-line-strong bg-surface px-3.5 text-left text-base text-ink tabular-nums hover:border-muted focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand aria-expanded:border-brand lg:w-60"
        >
          <CalendarIcon />
          <span className="min-w-0 flex-1 truncate">
            <span className="sr-only">{t("date")}: </span>
            {formatDayWithYear(date, locale)}
          </span>
        </DatePicker>
      </div>
      <div aria-busy={trips.isFetching} className="flex min-h-0 flex-1 flex-col gap-2">
        {trips.isPending ? (
          <div aria-hidden="true" className="h-56 animate-pulse rounded-xl border border-line" />
        ) : trips.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void trips.refetch()}>
                {tList("retry")}
              </Button>
            </div>
          </Alert>
        ) : (
          <>
            <p aria-live="polite" className="text-caption text-muted">
              {list.length === 0 ? t("empty") : t("count", { count: list.length })}
            </p>
            <ul className="min-h-0 overflow-y-auto rounded-xl border border-line">
              <li>
                <button
                  type="button"
                  aria-pressed={value === null}
                  data-testid="booking-trip-option-all"
                  className={cn(OPTION, "font-semibold")}
                  onClick={() => {
                    onPick(null);
                  }}
                >
                  {t("all")}
                </button>
              </li>
              {list.map((trip) => {
                const off = trip.status === "cancelled";
                return (
                  <li key={trip.id}>
                    <button
                      type="button"
                      aria-pressed={value === trip.id}
                      data-testid="booking-trip-option"
                      className={OPTION}
                      onClick={() => {
                        onPick(trip);
                      }}
                    >
                      <b
                        className={cn("w-12 flex-none text-lead tabular-nums", off && "text-muted")}
                      >
                        {formatTime(trip.departureAt)}
                      </b>
                      <span className="flex min-w-0 flex-1 flex-col gap-0.5 text-sm leading-snug">
                        <span className={cn("font-semibold", off && "text-muted")}>
                          {routeLabel(trip.origin, trip.destination, locale)}
                        </span>
                        <span className="text-caption text-muted">
                          {t("bus", { plate: trip.busPlate })}
                          {off ? ` · ${t("cancelled")}` : null}
                        </span>
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </>
        )}
      </div>
      <Button
        ref={closeRef}
        intent="outline"
        size="lg"
        data-testid="booking-trip-picker-close"
        className="mt-auto lg:mt-1 lg:self-end"
        onClick={onClose}
      >
        {t("close")}
      </Button>
    </ModalDialog>
  );
}

export interface TripFilterPickerProps {
  /** The chosen trip's ID (the URL's `tripId`), or null for all trips. */
  value: string | null;
  /** The chosen trip, when known, to name it; else it reads "เที่ยวที่เลือก". */
  selected: TripRef | null;
  /** The day the picker opens on when no trip is chosen (the start date or today). */
  defaultDate: string;
  today: string;
  onChange: (trip: DayTrip | null) => void;
  /** The visible label of the field. */
  labelId: string;
  testId: string;
  className?: string;
}

/**
 * The trip filter: a button naming the chosen trip (route and time) that
 * opens a picker of one day's trips. Picking a trip, or "ทุกเที่ยว", closes it.
 */
export function TripFilterPicker({
  value,
  selected,
  defaultDate,
  today,
  onChange,
  labelId,
  testId,
  className,
}: TripFilterPickerProps) {
  const t = useTranslations("bookings.filters");
  const locale = useLocale() as Locale;
  const buttonId = useId();
  const [open, setOpen] = useState(false);
  const known = selected !== null && selected.id === value ? selected : null;
  const text =
    value === null ? t("allTrips") : known ? tripFilterLabel(known, locale) : t("selectedTrip");
  // Open on the chosen trip's own day (Asia/Bangkok) when it is known.
  const initialDate = known
    ? new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bangkok" }).format(
        new Date(known.departureAt),
      )
    : defaultDate;

  return (
    <>
      <button
        id={buttonId}
        type="button"
        aria-haspopup="dialog"
        aria-labelledby={`${labelId} ${buttonId}`}
        data-testid={testId}
        title={text}
        onClick={() => {
          setOpen(true);
        }}
        className={cn(
          "flex h-11 items-center justify-between gap-2 rounded-field border border-line-strong bg-surface px-3.5 text-left text-sm text-ink-soft hover:border-muted focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
          className,
        )}
      >
        <span className="min-w-0 truncate">{text}</span>
        <Chevron />
      </button>
      {open ? (
        <TripPickerDialog
          value={value}
          initialDate={initialDate}
          today={today}
          onPick={(trip) => {
            setOpen(false);
            onChange(trip);
          }}
          onClose={() => {
            setOpen(false);
          }}
        />
      ) : null}
    </>
  );
}
