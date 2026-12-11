"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { flushSync } from "react-dom";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { errorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useBuses } from "../api/use-buses";
import { useCancelTrip, useSetBookingOpen, useSetStatus, useTrip } from "../api/use-trip-ops";
import { useTripClock } from "../hooks/use-trip-clock";
import type { TripOpsView } from "../types";
import { arrivesNextDay, todayInBangkok, tripListHref } from "../utils/trip-list";
import { overdueMinutes } from "../utils/trip-ops";
import { CancelTripDialog } from "./cancel-trip-dialog";
import { DeleteTripDialog } from "./delete-trip-dialog";
import { EditTripDialog } from "./edit-trip-dialog";
import { Spinner } from "./spinner";
import { TripBookingBox } from "./trip-booking-box";
import { TripDangerBox } from "./trip-danger-box";
import { TripInfoCard } from "./trip-info-card";
import { NextDayTag, OverdueChip, SourceBadge, StatusChip } from "./trip-parts";
import { TripSeatsBox } from "./trip-seats-box";
import { TripStaffBox } from "./trip-staff-box";
import { TripStatusBox } from "./trip-status-box";

/** The dialogs the page opens. */
type TripDialog = "edit" | "cancel" | "delete";

const codeOf = (error: unknown): string | null => (error ? parseApiError(error).code : null);

function BackLink({ departureAt }: { departureAt?: string }) {
  const t = useTranslations("trips.page");
  const locale = useLocale() as Locale;
  const href = departureAt
    ? tripListHref({ date: todayInBangkok(new Date(departureAt)) })
    : "/admin/trips";
  return (
    <Link
      href={href}
      data-testid="trip-back"
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-caption font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {t("back")}
      {departureAt ? (
        <span className="max-md:hidden">· {formatTripDate(departureAt, locale)}</span>
      ) : null}
    </Link>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="trip-page-loading">
      <div className="h-8 w-64 animate-pulse rounded-field bg-divider/60" />
      <div className="grid gap-3 md:grid-cols-3">
        {[0, 1, 2].map((i) => (
          <div key={i} className="h-32 animate-pulse rounded-card border border-line bg-surface" />
        ))}
      </div>
      <div className="h-40 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function NotFound() {
  const t = useTranslations();
  return (
    <div data-testid="trip-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.TRIP_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("trips.page.notFoundBody")}</p>
      </div>
    </div>
  );
}

/** P5 top: a cancelled trip with bookings still live; "ทำต่อ" re-runs the idempotent cancel. */
function UnfinishedCancelBanner({ tripId, count }: { tripId: string; count: number }) {
  const t = useTranslations("trips.page.unfinished");
  const tRoot = useTranslations();
  const resume = useCancelTrip(tripId);
  const errorCode = codeOf(resume.error);
  return (
    <div className="flex flex-col gap-2">
      <div
        role="note"
        data-testid="trip-cancel-unfinished"
        className="flex items-center justify-between gap-3 rounded-card border border-warn-border bg-warn-subtle px-3.5 py-2.5 text-sm text-warn-foreground max-md:flex-col max-md:items-stretch"
      >
        <span>
          <b>{t("title")}</b> {t("body", { count })}
        </span>
        <Button
          intent="outline"
          size="sm"
          data-testid="trip-cancel-resume"
          disabled={resume.isPending}
          aria-busy={resume.isPending}
          className="flex-none"
          onClick={() => {
            resume.mutate();
          }}
        >
          {resume.isPending ? <Spinner /> : null}
          {t("resume")}
        </Button>
      </div>
      {errorCode ? (
        <Alert tone="error" data-testid="trip-cancel-resume-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}
    </div>
  );
}

function TripHeader({ trip, now }: { trip: TripOpsView; now: number }) {
  const t = useTranslations("trips.page");
  const locale = useLocale() as Locale;
  const cancelled = trip.status === "cancelled";
  const minutes = trip.overdue ? overdueMinutes(trip.departureAt, now) : 0;
  const duration =
    minutes < 60
      ? t("duration.minutes", { count: minutes })
      : t("duration.hours", { count: Math.floor(minutes / 60) });
  return (
    <div className="-mt-2 flex flex-col gap-1">
      <h1
        className={cn(
          "text-heading leading-tight font-bold tabular-nums lg:text-title",
          cancelled && "text-faint line-through",
        )}
      >
        {formatTime(trip.departureAt)} → {formatTime(trip.arrivalAt)}{" "}
        {arrivesNextDay(trip) ? <NextDayTag /> : null}
      </h1>
      <p className="text-sm text-muted">{routeLabel(trip.origin, trip.destination, locale)}</p>
      <div className="mt-1 flex flex-wrap items-center gap-1.5">
        {cancelled ? <StatusChip chip="cancelled" /> : null}
        <SourceBadge source={trip.source} long />
        {trip.overdue ? <OverdueChip>{t("overdue", { duration })}</OverdueChip> : null}
        {/* A plain link: the bookings feature reads the trip filter from the URL. */}
        <Link
          href={`/admin/bookings?tripId=${encodeURIComponent(trip.id)}`}
          data-testid="trip-bookings-link"
          className="ml-auto inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-brand md:min-h-0"
        >
          {t("viewBookings")} <span aria-hidden="true">›</span>
        </Link>
      </div>
    </div>
  );
}

/**
 * /admin/trips/:tripId (P1–P3, P5; layout B): header, the status / booking /
 * seats boxes, trip info and staff, then the danger box. Below md every box
 * stacks (P2). The server's rules (`allowedSteps`, `cancellable`,
 * `deleteBlock`) decide what is offered; every write re-checks them.
 */
export function TripPage({
  tripId,
  passengersBox,
}: {
  tripId: string;
  /** The passengers box, injected by the route so `trips` need not import `check-in`. */
  passengersBox?: ReactNode;
}) {
  const t = useTranslations("trips.page");
  // Set once the trip is deleted: it no longer exists, so nothing may fetch or show it.
  const [deleted, setDeleted] = useState(false);
  const query = useTrip(deleted ? "" : tripId);
  const buses = useBuses();
  const setStatus = useSetStatus(tripId);
  const setBooking = useSetBookingOpen(tripId);
  // Opened by the info card and the danger box; each dialog mounts only while open.
  const [dialog, setDialog] = useState<TripDialog | null>(null);
  // The rules were judged when the server answered; time-based copy reads that moment
  // until the next boundary (cutoff, depart window, departure), which refetches.
  const now = useTripClock(query.data ? [query.data] : [], query.dataUpdatedAt, () => {
    if (!deleted) void query.refetch();
  });

  if (deleted) return <Skeleton />;
  const error = query.error ? parseApiError(query.error) : null;
  if (error?.status === 404) return <NotFound />;
  if (query.isPending) return <Skeleton />;
  if (!query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
              {t("retry")}
            </Button>
          </div>
        </Alert>
      </div>
    );
  }

  const trip = query.data;
  const busType = buses.data?.find((b) => b.plate === trip.busPlate)?.type;
  return (
    <div data-testid="trip-page" className="flex flex-col gap-4 lg:gap-5">
      {trip.unfinishedCancel > 0 ? (
        <UnfinishedCancelBanner tripId={trip.id} count={trip.unfinishedCancel} />
      ) : null}
      <BackLink departureAt={trip.departureAt} />
      <TripHeader trip={trip} now={now} />
      <div className="grid gap-3 md:grid-cols-3">
        <TripStatusBox
          trip={trip}
          busy={setStatus.isPending}
          errorCode={codeOf(setStatus.error)}
          onStep={(to) => {
            setStatus.mutate(to);
          }}
        />
        <TripBookingBox
          trip={trip}
          now={now}
          busy={setBooking.isPending}
          errorCode={codeOf(setBooking.error)}
          onToggle={(open) => {
            setBooking.mutate(open);
          }}
        />
        <TripSeatsBox tripId={trip.id} seats={trip.seats} />
      </div>
      {trip.status === "cancelled" && trip.scheduleId !== null ? (
        <p className="text-sm text-faint" data-testid="trip-no-regenerate">
          {t("noRegenerate", { time: formatTime(trip.departureAt) })}
        </p>
      ) : null}
      <div
        className={cn(
          "grid gap-3",
          passengersBox ? "lg:grid-cols-[1.3fr_1fr_1fr]" : "lg:grid-cols-[1.3fr_1fr]",
        )}
      >
        <TripInfoCard
          trip={trip}
          busType={busType}
          onEdit={() => {
            setDialog("edit");
          }}
        />
        <TripStaffBox coverage={trip.coverage} />
        {passengersBox}
      </div>
      <TripDangerBox
        trip={trip}
        onCancel={() => {
          setDialog("cancel");
        }}
        onDelete={() => {
          setDialog("delete");
        }}
      />
      {dialog === "edit" ? (
        <EditTripDialog
          trip={trip}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
      {dialog === "cancel" ? (
        <CancelTripDialog
          trip={trip}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
      {dialog === "delete" ? (
        <DeleteTripDialog
          trip={trip}
          onDeleted={() => {
            // Committed before the detail query is removed, so no re-render can refetch it.
            flushSync(() => {
              setDeleted(true);
            });
          }}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
    </div>
  );
}
