"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { CalendarIcon, DatePicker } from "@/components/date-picker";
import { Dropdown } from "@/components/dropdown";
import { ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { parseApiError } from "@/lib/api-error";
import { formatTripDate, type Locale } from "@/lib/format-date";
import { provinceLabels } from "@/lib/station-label";
import { useAssignTrip, useTripsForDay } from "../api/use-staff";
import type { PickerTrip, StaffMember } from "../types";
import {
  filterTrips,
  filterTripsByProvince,
  todayInBangkok,
  tripProvinces,
  writeErrorView,
  type WriteErrorView,
} from "../utils/staff";
import { TripPickerRow } from "./trip-picker-row";
import { WriteErrorAlert } from "./write-error-alert";

/**
 * S4 (desktop modal) / S10 (full-height sheet): a day (today onwards, from a
 * calendar), origin and destination province filters and a route search over
 * that loaded day. Assigning keeps the dialog open.
 */
export function AddTripDialog({ member, onClose }: { member: StaffMember; onClose: () => void }) {
  const t = useTranslations("staff.tripPicker");
  const tStaff = useTranslations("staff");
  const locale = useLocale() as Locale;
  const titleId = useId();
  const searchRef = useRef<HTMLInputElement>(null);
  const dateLabelId = useId();
  const [today] = useState(() => todayInBangkok(new Date()));
  const [date, setDate] = useState(today);
  const [query, setQuery] = useState("");
  const [origin, setOrigin] = useState("");
  const [destination, setDestination] = useState("");
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const [error, setError] = useState<{ view: WriteErrorView; trip: PickerTrip } | null>(null);
  const trips = useTripsForDay(date, member.id, true);
  const assign = useAssignTrip(member.id);

  const onAssign = async (trip: PickerTrip) => {
    setError(null);
    setPendingIds((ids) => new Set(ids).add(trip.id));
    try {
      // Resolves after the hook's refetch, so the row already reads "assigned".
      await assign.mutateAsync(trip.id);
    } catch (raw) {
      setError({ view: writeErrorView(parseApiError(raw)), trip });
    } finally {
      setPendingIds((ids) => {
        const next = new Set(ids);
        next.delete(trip.id);
        return next;
      });
    }
  };

  const all = trips.data ?? [];
  const origins = tripProvinces(all, "origin", locale);
  // Destinations reachable from the chosen origin; a stale choice reads as "all".
  const destinations = tripProvinces(
    filterTripsByProvince(all, origin || undefined, undefined),
    "destination",
    locale,
  );
  const originLabels = provinceLabels(
    all.map((t) => t.origin),
    locale,
  );
  const destLabels = provinceLabels(
    all.map((t) => t.destination),
    locale,
  );
  const from = origins.includes(origin) ? origin : "";
  const to = destinations.includes(destination) ? destination : "";
  const shown = filterTrips(
    filterTripsByProvince(all, from || undefined, to || undefined),
    query,
    locale,
  );
  const filtering = query.trim() !== "" || from !== "" || to !== "";
  const hasHome = member.preset === "checker" && member.homeStations.length > 0;

  return (
    <ModalDialog
      busy={pendingIds.size > 0}
      onClose={onClose}
      initialFocusRef={searchRef}
      labelledBy={titleId}
      testId="add-trip-dialog"
      className="open:flex open:flex-col max-lg:h-[92dvh] lg:w-180"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title", { name: member.name })}
      </h2>
      {error ? (
        <WriteErrorAlert
          view={error.view}
          trip={error.trip}
          locale={locale}
          testId="trip-picker-error"
        />
      ) : null}
      <div className="flex flex-col gap-3 lg:flex-row">
        <div className="flex flex-col gap-1.5 lg:w-60 lg:flex-none">
          <label id={dateLabelId} htmlFor="trip-picker-date" className="text-sm font-semibold">
            {t("date")}
          </label>
          <DatePicker
            id="trip-picker-date"
            data-testid="trip-picker-date"
            value={date}
            min={today}
            today={today}
            locale={locale}
            onChange={setDate}
            labels={{
              dialog: t("pickDate"),
              prevMonth: t("prevMonth"),
              nextMonth: t("nextMonth"),
              today: t("today"),
            }}
            triggerClassName="flex h-field w-full items-center gap-2.5 rounded-field border border-line-strong bg-surface px-3.5 text-left text-base text-ink tabular-nums hover:border-muted focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand aria-expanded:border-brand max-md:min-h-touch"
          >
            <CalendarIcon className="size-4.5" />
            <span className="min-w-0 flex-1 truncate">
              {formatTripDate(`${date}T12:00:00+07:00`, locale)}
            </span>
            {date === today ? (
              <span className="rounded-full bg-brand-subtle px-2 py-px text-xs font-semibold text-brand-subtle-foreground">
                {t("today")}
              </span>
            ) : null}
          </DatePicker>
        </div>
        <div className="flex-1">
          <TextField
            ref={searchRef}
            id="trip-picker-search"
            field="search"
            type="search"
            label={t("search")}
            placeholder={t("placeholder")}
            autoComplete="off"
            value={query}
            onChange={(event) => {
              setQuery(event.target.value);
            }}
          />
        </div>
      </div>
      <div className="flex flex-col gap-3 sm:flex-row">
        <Dropdown
          aria-label={t("origin")}
          data-testid="trip-picker-origin"
          value={from}
          options={[
            { value: "", label: t("allOrigins") },
            ...origins.map((p) => ({ value: p, label: originLabels.get(p) ?? p })),
          ]}
          onChange={(v) => {
            setOrigin(v);
            // Keep the destination only if the new origin still reaches it.
            const reach = tripProvinces(
              filterTripsByProvince(all, v || undefined, undefined),
              "destination",
            );
            if (!reach.includes(destination)) setDestination("");
          }}
          disabled={all.length === 0}
          wrapperClassName="flex-1"
          className="h-11 text-sm text-ink-soft"
        />
        <Dropdown
          aria-label={t("destination")}
          data-testid="trip-picker-destination"
          value={to}
          options={[
            { value: "", label: t("allDestinations") },
            ...destinations.map((p) => ({ value: p, label: destLabels.get(p) ?? p })),
          ]}
          onChange={setDestination}
          disabled={all.length === 0}
          wrapperClassName="flex-1"
          className="h-11 text-sm text-ink-soft"
        />
      </div>
      <div aria-busy={trips.isFetching} className="flex min-h-0 flex-1 flex-col gap-3.5">
        {trips.isPending ? (
          <div aria-hidden="true" className="h-56 animate-pulse rounded-xl border border-line" />
        ) : trips.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void trips.refetch()}>
                {tStaff("retry")}
              </Button>
            </div>
          </Alert>
        ) : all.length === 0 ? (
          <p className="rounded-xl border border-line px-3.5 py-6 text-center text-sm text-muted">
            {t("empty")}
          </p>
        ) : (
          <>
            <p
              aria-live="polite"
              className="text-caption text-muted"
              data-testid="trip-picker-count"
            >
              {filtering
                ? t("countFiltered", { shown: shown.length, total: all.length })
                : t("count", { count: all.length })}
            </p>
            {shown.length === 0 ? (
              <p className="rounded-xl border border-line px-3.5 py-6 text-center text-sm text-muted">
                {t("noMatch")}
              </p>
            ) : (
              <ul className="min-h-0 overflow-y-auto rounded-xl border border-line">
                {shown.map((trip) => (
                  <TripPickerRow
                    key={trip.id}
                    trip={trip}
                    locale={locale}
                    pending={pendingIds.has(trip.id)}
                    disabled={member.status === "inactive"}
                    onAssign={() => void onAssign(trip)}
                  />
                ))}
              </ul>
            )}
          </>
        )}
      </div>
      {hasHome ? (
        <p className="text-caption leading-normal text-muted">{t("arrivalNote")}</p>
      ) : null}
      <Button
        intent="outline"
        size="lg"
        data-testid="trip-picker-done"
        className="mt-auto lg:mt-1 lg:self-end"
        onClick={onClose}
      >
        {t("done")}
      </Button>
    </ModalDialog>
  );
}
