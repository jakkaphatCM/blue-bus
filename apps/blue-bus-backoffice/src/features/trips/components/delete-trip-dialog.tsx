"use client";

import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useId, useRef } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useDeleteTrip } from "../api/use-trip-ops";
import type { TripOpsView } from "../types";
import { todayInBangkok, tripListHref } from "../utils/trip-list";
import { deleteBlockedReason } from "../utils/trip-ops";
import { Spinner } from "./spinner";

export interface DeleteTripViewProps {
  trip: TripOpsView;
  busy: boolean;
  /** The delete went through: the page is on its way out, so nothing may be sent again. */
  deleted: boolean;
  error: ApiError | null;
  onConfirm: () => void;
  onClose: () => void;
}

/** P6: delete a one-off trip that never had a booking; its staff assignments go with it. */
export function DeleteTripView({
  trip,
  busy,
  deleted,
  error,
  onConfirm,
  onClose,
}: DeleteTripViewProps) {
  const t = useTranslations("trips.page.delete");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const titleId = useId();
  const backRef = useRef<HTMLButtonElement | null>(null);
  const assigned = trip.coverage.filter((c) => c.via === "assigned");
  // A failed delete reads its own reason; else a refetch may have blocked it since the page loaded.
  const reason = error ? deleteBlockedReason(error) : trip.deleteBlock;
  const showError = error !== null || trip.deleteBlock !== null;
  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={backRef}
      labelledBy={titleId}
      testId="delete-trip-dialog"
      className="lg:w-130"
    >
      <div className="flex flex-col gap-1">
        <h2 id={titleId} className="text-lg font-bold">
          {t("title", {
            time: formatTime(trip.departureAt),
            route: routeLabel(trip.origin, trip.destination, locale),
          })}
        </h2>
        <p className="text-sm text-muted">
          {t("sub", { date: formatTripDate(trip.departureAt, locale) })}
        </p>
      </div>
      <p className="text-sm" data-testid="delete-trip-body">
        {t("body")}
        {assigned.length > 0
          ? ` ${t("staff", { count: assigned.length, names: assigned.map((c) => c.name).join(", ") })}`
          : null}
      </p>
      {showError ? (
        <Alert tone="error" data-testid="delete-trip-error">
          {reason ? t(`blocked.${reason}`) : error ? tRoot(errorMessageKey(error.code)) : null}
        </Alert>
      ) : null}
      <div className={cn(DIALOG_ACTIONS, "max-lg:flex-row-reverse max-lg:*:flex-1")}>
        <Button
          intent="danger-solid"
          size="lg"
          data-testid="delete-trip-confirm"
          disabled={busy || deleted || trip.deleteBlock !== null}
          aria-busy={busy}
          onClick={onConfirm}
        >
          {busy ? <Spinner /> : null}
          {t("confirm")}
        </Button>
        <Button ref={backRef} intent="outline" size="lg" disabled={busy} onClick={onClose}>
          {t("back")}
        </Button>
      </div>
    </ModalDialog>
  );
}

export interface DeleteTripDialogProps {
  trip: TripOpsView;
  onClose: () => void;
  /** Called once the trip is deleted, as the page leaves for the list. */
  onDeleted: () => void;
}

export function DeleteTripDialog({ trip, onClose, onDeleted }: DeleteTripDialogProps) {
  const router = useRouter();
  const remove = useDeleteTrip(trip.id, {
    flag: onDeleted,
    // The trip is gone: leave for its day's list rather than refetch it.
    navigate: () => {
      router.replace(tripListHref({ date: todayInBangkok(new Date(trip.departureAt)) }));
    },
  });
  return (
    <DeleteTripView
      trip={trip}
      busy={remove.isPending}
      deleted={remove.isSuccess}
      error={remove.error ? parseApiError(remove.error) : null}
      onConfirm={() => {
        remove.mutate();
      }}
      onClose={onClose}
    />
  );
}
