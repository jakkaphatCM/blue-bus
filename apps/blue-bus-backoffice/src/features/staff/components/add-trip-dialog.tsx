"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { useAssignTrip, useTripsForDay } from "../api/use-staff";
import type { PickerTrip, StaffMember } from "../types";
import { filterTrips, todayInBangkok, writeErrorView, type WriteErrorView } from "../utils/staff";
import { TripPickerRow } from "./trip-picker-row";
import { WriteErrorAlert } from "./write-error-alert";

/**
 * S4 (desktop modal) / S10 (full-height sheet): a day (today onwards) and a
 * route search over that loaded day. Assigning keeps the dialog open.
 */
export function AddTripDialog({ member, onClose }: { member: StaffMember; onClose: () => void }) {
  const t = useTranslations("staff.tripPicker");
  const tStaff = useTranslations("staff");
  const locale = useLocale() as Locale;
  const titleId = useId();
  const dateRef = useRef<HTMLInputElement>(null);
  const [today] = useState(() => todayInBangkok(new Date()));
  const [date, setDate] = useState(today);
  const [query, setQuery] = useState("");
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const [error, setError] = useState<{ view: WriteErrorView; trip: PickerTrip } | null>(null);
  const trips = useTripsForDay(date, member.id, date !== "");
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
  const shown = filterTrips(all, query, locale);
  const filtering = query.trim() !== "";
  const hasHome = member.preset === "checker" && member.homeStations.length > 0;

  return (
    <ModalDialog
      busy={pendingIds.size > 0}
      onClose={onClose}
      initialFocusRef={dateRef}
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
        <div className="lg:w-55 lg:flex-none">
          <TextField
            ref={dateRef}
            id="trip-picker-date"
            field="date"
            type="date"
            label={t("date")}
            min={today}
            value={date}
            onChange={(event) => {
              setDate(event.target.value);
            }}
            className="tabular-nums"
          />
        </div>
        <div className="flex-1">
          <TextField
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
      <div aria-busy={trips.isFetching} className="flex min-h-0 flex-1 flex-col gap-3.5">
        {date === "" ? (
          <p className="rounded-xl border border-line px-3.5 py-6 text-center text-sm text-muted">
            {t("pickDate")}
          </p>
        ) : trips.isPending ? (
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
