"use client";

import Link from "next/link";
import { useId } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Button, buttonVariants } from "@/components/button";
import { UndoIcon } from "@/components/undo-icon";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { departAvailableAt, primaryStep, undoStep, type TripStep } from "@/features/trips";
import type { StaffTripView } from "../types";
import { checkInOpen, showCheckInBar } from "../utils/staff-trips";
import { RouteText } from "./route-text";

const STATUS_TONE: Record<StaffTripView["status"], string> = {
  scheduled: "border-success-border bg-success-subtle text-success-foreground",
  departed: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  completed: "border-divider bg-surface-sunken text-ink-soft",
  cancelled: "border-divider bg-surface-sunken text-muted",
};

/** The mockup's `.btn.dis` on the card: an outline button with grey text, not a faded primary. */
const WAITING_OUTLINE =
  "border-divider text-faint hover:bg-surface hover:text-faint disabled:opacity-100";

/** The mockup's `.btn.sm` in the table: 32px tall, a 44px tap area kept by a pseudo-element. */
const TABLE_BUTTON =
  "relative min-h-8 min-w-0 px-2.5 py-1 text-caption font-semibold before:absolute before:inset-x-0 before:-inset-y-1.5";

const FOCUS_RING =
  "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";

export interface StaffTripRowProps {
  trip: StaffTripView;
  /** P7 card on mobile, P8 table row from md. */
  layout: "card" | "row";
  busy: boolean;
  /** `can("update", "TripStatus")`. */
  canStep: boolean;
  onStep: (to: TripStep) => void;
}

function CheckInBar({ trip, className }: { trip: StaffTripView; className?: string }) {
  const pct = Math.min(100, Math.round((trip.checkedIn / trip.passengers) * 100));
  return (
    <div
      aria-hidden="true"
      data-testid="staff-trip-checkin-bar"
      className={cn("h-2 overflow-hidden rounded-full bg-surface-sunken", className)}
    >
      <div className="h-full rounded-full bg-success" style={{ width: `${String(pct)}%` }} />
    </div>
  );
}

function StatusChip({ status, id }: { status: StaffTripView["status"]; id?: string }) {
  const t = useTranslations("trips.list.status");
  return (
    <span
      id={id}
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
 * depart window a scheduled trip shows "ออกแล้ว" disabled with the time it opens. A trip whose
 * check-in window is open is highlighted and offers "เปิดเที่ยว · เช็กอิน"; every other card is
 * itself the link to the trip page (C1). Every table row opens the trip (C2).
 */
export function StaffTripRow({ trip, layout, busy, canStep, onStep }: StaffTripRowProps) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  const metaId = useId();
  const statusId = useId();
  const next = primaryStep(trip);
  const undo = undoStep(trip);
  const waiting = next === null && trip.status === "scheduled";
  const step = next ?? (waiting ? "departed" : null);
  const route = routeLabel(trip.origin, trip.destination, locale);
  const time = `${formatTime(trip.departureAt)} → ${formatTime(trip.arrivalAt)}`;
  const sold = [trip.seatsSold, trip.capacity].join("/");
  const tripHref = `/staff/trips/${encodeURIComponent(trip.id)}`;
  // Device clock, only for these hints: the server enforces the window and the next refetch
  // (any status step or focus) re-renders them.
  const open = checkInOpen(trip);
  const opensLater = trip.status === "scheduled" && !open;
  const bar = showCheckInBar(trip);
  const cancelled = trip.status === "cancelled";
  const checkIn = [trip.checkedIn, trip.passengers].join("/");
  const opensTime = formatTime(trip.checkInOpensAt);
  const departTime = departAvailableAt(trip);
  const plate = t("bus", { plate: trip.busPlate.split(" ")[0] ?? trip.busPlate });

  const stepLabel = !waiting
    ? t(`step.${step ?? "departed"}`)
    : layout === "row"
      ? t("step.departed")
      : open
        ? t("stepWaitingShort", { time: departTime })
        : t("stepWaiting", { time: departTime });

  const stepButton =
    canStep && step !== null ? (
      <Button
        size="sm"
        intent={waiting && layout === "card" ? "outline" : "primary"}
        data-testid="staff-trip-step"
        data-waiting={waiting}
        disabled={waiting || busy}
        aria-busy={busy}
        title={waiting && layout === "row" ? t("availableAt", { time: departTime }) : undefined}
        className={cn(
          "whitespace-nowrap",
          layout === "row" ? TABLE_BUTTON : open ? "shrink-0" : "flex-1",
          waiting && layout === "card" && WAITING_OUTLINE,
        )}
        onClick={() => {
          onStep(step);
        }}
      >
        {stepLabel}
        {waiting && layout === "row" ? (
          <span className="sr-only"> · {t("availableAt", { time: departTime })}</span>
        ) : null}
      </Button>
    ) : null;

  const undoButton =
    canStep && undo !== null ? (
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
        <UndoIcon />
        {layout === "card" ? t(`undo.${undo}`) : t("undoShort")}
      </button>
    ) : null;

  if (layout === "card") {
    const main = (
      <>
        {trip.carriedOver ? (
          <p
            data-testid="staff-trip-carried"
            className="text-caption font-semibold text-warn-foreground"
          >
            {t("fromYesterday")}
          </p>
        ) : null}
        <span className="flex items-center justify-between gap-2 py-1">
          <b className="tabular-nums">{time}</b>
          <StatusChip status={trip.status} id={statusId} />
        </span>
        <p className="text-sm leading-snug text-ink-soft">
          <RouteText route={route} />
        </p>
        <p id={metaId} className="text-caption text-muted tabular-nums">
          {plate} · {t("soldCount", { count: sold })}
          {cancelled ? null : (
            <>
              {" · "}
              <span
                data-testid="staff-trip-checkin"
                className={trip.checkedIn > 0 ? "font-bold text-success-foreground" : undefined}
              >
                {t("checkInCount", { count: checkIn })}
              </span>
              {opensLater ? ` · ${t("checkInOpens", { time: opensTime })}` : null}
            </>
          )}
        </p>
        {bar ? <CheckInBar trip={trip} className="mt-2" /> : null}
      </>
    );
    return (
      <li
        data-testid="staff-trip-row"
        data-check-in-open={open}
        className={cn(
          "rounded-card border bg-surface p-3.5 md:hidden",
          open ? "border-brand" : "border-line",
        )}
      >
        {open ? (
          <div>{main}</div>
        ) : (
          <Link
            href={tripHref}
            data-testid="staff-trip-card-link"
            aria-label={t("cardLink", { time, route })}
            aria-describedby={`${statusId} ${metaId}`}
            className={cn(
              "-m-1 block rounded-field p-1 font-normal text-ink hover:text-ink hover:no-underline",
              FOCUS_RING,
            )}
          >
            {main}
          </Link>
        )}
        {open || stepButton ? (
          <div className="mt-2 flex gap-2">
            {open ? (
              <Link
                href={tripHref}
                data-testid="staff-trip-open"
                className={cn(
                  buttonVariants({ size: "sm" }),
                  "min-w-0 flex-1 text-center whitespace-nowrap",
                )}
              >
                {t("openTrip")}
              </Link>
            ) : null}
            {stepButton}
          </div>
        ) : null}
        {undoButton ? <div className="mt-1.5">{undoButton}</div> : null}
      </li>
    );
  }
  return (
    <tr
      data-testid="staff-trip-row"
      data-check-in-open={open}
      className={cn(
        // `relative` makes the route link's overlay cover the whole row.
        "relative border-b border-line align-middle last:border-b-0",
        open && "bg-surface-muted",
      )}
    >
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
      <td className="px-3.5 py-3 whitespace-nowrap">
        <Link
          href={tripHref}
          data-testid="staff-trip-open"
          className={cn(
            "rounded-sm after:absolute after:inset-0 hover:underline",
            FOCUS_RING,
            open ? "font-semibold text-brand" : "font-normal text-ink hover:text-ink",
          )}
        >
          {route}
          {open ? " ›" : null}
        </Link>
      </td>
      <td className="px-3.5 py-3 whitespace-nowrap text-muted tabular-nums">{sold}</td>
      <td className="px-3.5 py-3 whitespace-nowrap tabular-nums" data-testid="staff-trip-checkin">
        {cancelled ? (
          <span className="text-muted">—</span>
        ) : opensLater && trip.checkedIn === 0 ? (
          <span className="text-muted">
            {checkIn} · {t("checkInOpensShort", { time: opensTime })}
          </span>
        ) : (
          <>
            <b className={trip.checkedIn > 0 ? "text-success-foreground" : "text-muted"}>
              {checkIn}
            </b>
            {bar ? <CheckInBar trip={trip} className="mt-1 w-24" /> : null}
          </>
        )}
      </td>
      <td className="px-3.5 py-3">
        <StatusChip status={trip.status} />
      </td>
      <td className="relative z-10 px-3.5 py-3 text-right whitespace-nowrap">
        {stepButton || undoButton ? (
          <span className="inline-flex flex-col items-end gap-1">
            {stepButton}
            {undoButton}
          </span>
        ) : null}
      </td>
    </tr>
  );
}
