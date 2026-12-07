"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useCancelPreview, useCancelTrip } from "../api/use-trip-ops";
import type { CancelPreview, TripOpsView } from "../types";
import { cancelLines, overdueMinutes } from "../utils/trip-ops";
import { Spinner } from "./spinner";

const DIALOG_CLASS = "lg:w-130";

export interface CancelTripViewProps {
  trip: TripOpsView;
  /** Null while the preview loads or when it failed. */
  preview: CancelPreview | null;
  previewFailed: boolean;
  /** The preview's own words for the departure that has passed, read at `now`. */
  now: number;
  busy: boolean;
  errorCode: string | null;
  onConfirm: () => void;
  onClose: () => void;
}

/** P3/P6: the confirmation, with only the consequences that apply and a red confirm button. */
export function CancelTripView({
  trip,
  preview,
  previewFailed,
  now,
  busy,
  errorCode,
  onConfirm,
  onClose,
}: CancelTripViewProps) {
  const t = useTranslations("trips.page.cancel");
  const tDuration = useTranslations("trips.page.duration");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const titleId = useId();
  const backRef = useRef<HTMLButtonElement | null>(null);
  const lines = preview ? cancelLines(preview) : [];
  const minutes = preview?.overdue ? overdueMinutes(trip.departureAt, now) : 0;
  const duration =
    minutes < 60
      ? tDuration("minutes", { count: minutes })
      : tDuration("hours", { count: Math.floor(minutes / 60) });
  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={backRef}
      labelledBy={titleId}
      testId="cancel-trip-dialog"
      className={DIALOG_CLASS}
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
      {preview?.overdue ? (
        <Alert tone="error" data-testid="cancel-trip-overdue" className="font-semibold">
          ⚠ {t("overdue", { duration })}
        </Alert>
      ) : null}
      {preview ? (
        lines.length > 0 ? (
          <div
            data-testid="cancel-trip-lines"
            className="rounded-field border border-danger-border bg-danger-subtle px-3.5 py-3 text-sm text-danger"
          >
            <b>{t("willHappen")}</b>
            <ul className="mt-1.5 flex list-disc flex-col gap-1 pl-5">
              {lines.map((line) => (
                <li key={line.key} data-testid={`cancel-trip-line-${line.key}`}>
                  {t(line.key, { count: line.count })}
                </li>
              ))}
            </ul>
          </div>
        ) : (
          <p className="text-sm text-muted" data-testid="cancel-trip-none">
            {t("none")}
          </p>
        )
      ) : previewFailed ? (
        <Alert tone="error" data-testid="cancel-trip-preview-error">
          {t("loadError")}
        </Alert>
      ) : (
        <div className="flex items-center gap-2 py-3 text-sm text-muted" role="status">
          <Spinner />
          {t("loading")}
        </div>
      )}
      {errorCode ? (
        <Alert tone="error" data-testid="cancel-trip-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}
      <div className={cn(DIALOG_ACTIONS, "max-lg:flex-row-reverse max-lg:*:flex-1")}>
        <Button
          intent="danger-solid"
          size="lg"
          data-testid="cancel-trip-confirm"
          disabled={busy || preview === null}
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

export interface CancelTripDialogProps {
  trip: TripOpsView;
  onClose: () => void;
}

/**
 * Loads the preview when it opens (never cached), then cancels. A success closes the
 * dialog: the refetched page shows the cancelled state or the "not finished" banner.
 */
export function CancelTripDialog({ trip, onClose }: CancelTripDialogProps) {
  const preview = useCancelPreview(trip.id, true);
  const cancel = useCancelTrip(trip.id);
  // The overdue wording reads the moment the dialog opened.
  const [now] = useState(() => Date.now());
  return (
    <CancelTripView
      trip={trip}
      preview={preview.data ?? null}
      previewFailed={preview.isError}
      now={now}
      busy={cancel.isPending}
      errorCode={cancel.error ? parseApiError(cancel.error).code : null}
      onConfirm={() => {
        cancel.mutate(undefined, { onSuccess: onClose });
      }}
      onClose={onClose}
    />
  );
}
