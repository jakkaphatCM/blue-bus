"use client";

import { useLocale, useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { departAvailableAt, primaryStep, undoStep, type TripStep } from "@/features/trips";
import type { StaffTripView } from "../types";

const STATUS_TONE: Record<StaffTripView["status"], string> = {
  scheduled: "border-success-border bg-success-subtle text-success-foreground",
  departed: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  completed: "border-divider bg-surface-sunken text-ink-soft",
  cancelled: "border-divider bg-surface-sunken text-muted",
};

export interface StaffTripRowProps {
  trip: StaffTripView;
  /** P7 card on mobile, P8 table row from md. */
  layout: "card" | "row";
  busy: boolean;
  /** `can("update", "TripStatus")`. */
  canStep: boolean;
  onStep: (to: TripStep) => void;
}

function StatusChip({ status }: { status: StaffTripView["status"] }) {
  const t = useTranslations("trips.list.status");
  return (
    <span
      data-testid="staff-trip-status"
      data-status={status}
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        STATUS_TONE[status],
      )}
    >
      {t(status)}
    </span>
  );
}

/**
 * One trip of the Staff home. The one next step is the server's `allowedSteps`; before the
 * depart window a scheduled trip shows "ออกแล้ว" disabled with the time it opens.
 */
export function StaffTripRow({ trip, layout, busy, canStep, onStep }: StaffTripRowProps) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  const next = primaryStep(trip);
  const undo = undoStep(trip);
  const waiting = next === null && trip.status === "scheduled";
  const step = next ?? (waiting ? "departed" : null);
  const route = routeLabel(trip.origin, trip.destination, locale);
  const time = `${formatTime(trip.departureAt)} → ${formatTime(trip.arrivalAt)}`;
  const sold = [trip.seatsSold, trip.capacity].join("/");
  const plate = t("bus", { plate: trip.busPlate.split(" ")[0] ?? trip.busPlate });

  const stepButton =
    canStep && (step === "departed" || step === "completed") ? (
      <Button
        size="sm"
        data-testid="staff-trip-step"
        disabled={waiting || busy}
        aria-busy={busy}
        className={layout === "card" ? "mt-2 w-full" : undefined}
        onClick={() => {
          onStep(step);
        }}
      >
        {waiting && layout === "card"
          ? t("stepWaiting", { time: departAvailableAt(trip) })
          : t(`step.${step}`)}
      </Button>
    ) : null;

  const undoButton =
    canStep && (undo === "scheduled" || undo === "departed") ? (
      <button
        type="button"
        data-testid="staff-trip-undo"
        disabled={busy}
        aria-label={t(`undo.${undo}`)}
        onClick={() => {
          onStep(undo);
        }}
        className="inline-flex min-h-touch items-center gap-1 text-caption font-semibold text-brand hover:underline disabled:opacity-60 md:min-h-0"
      >
        <span aria-hidden="true">↶</span>
        {layout === "card" ? t(`undo.${undo}`) : t("undoShort")}
      </button>
    ) : null;

  if (layout === "card") {
    return (
      <li
        data-testid="staff-trip-row"
        className="rounded-card border border-line bg-surface p-3.5 md:hidden"
      >
        {trip.carriedOver ? (
          <p
            data-testid="staff-trip-carried"
            className="text-caption font-semibold text-warn-foreground"
          >
            {t("fromYesterday")}
          </p>
        ) : null}
        <div className="flex items-center justify-between gap-2 py-1">
          <b className="tabular-nums">{time}</b>
          <StatusChip status={trip.status} />
        </div>
        <p className="text-sm leading-snug text-ink-soft">{route}</p>
        <p className="text-caption text-muted tabular-nums">
          {plate} · {sold}
        </p>
        {stepButton}
        {undoButton ? <div className="mt-1.5">{undoButton}</div> : null}
      </li>
    );
  }
  return (
    <tr data-testid="staff-trip-row" className="border-b border-line align-middle last:border-b-0">
      <td className="px-3.5 py-3 whitespace-nowrap tabular-nums">
        {trip.carriedOver ? (
          <span
            data-testid="staff-trip-carried"
            className="mb-0.5 block text-caption font-semibold text-warn-foreground"
          >
            {t("fromYesterday")}
          </span>
        ) : null}
        <b>{formatTime(trip.departureAt)}</b> → {formatTime(trip.arrivalAt)}
      </td>
      <td className="px-3.5 py-3 leading-snug">{route}</td>
      <td className="px-3.5 py-3 whitespace-nowrap text-muted">{plate}</td>
      <td className="px-3.5 py-3 text-right text-muted tabular-nums">{sold}</td>
      <td className="px-3.5 py-3">
        <StatusChip status={trip.status} />
      </td>
      <td className="px-3.5 py-3 text-right whitespace-nowrap">
        <span className="flex flex-col items-end gap-1">
          {stepButton}
          {waiting ? (
            <span className="text-caption text-faint">
              {t("availableAt", { time: departAvailableAt(trip) })}
            </span>
          ) : null}
          {undoButton}
        </span>
      </td>
    </tr>
  );
}
