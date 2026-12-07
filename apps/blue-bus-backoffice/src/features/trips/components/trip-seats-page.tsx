"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useBuses } from "../api/use-buses";
import { useBlockSeats, useTrip, useTripSeats, useUnblockSeats } from "../api/use-trip-ops";
import type { AdminSeat, AdminSeatMap, TripOpsView } from "../types";
import { splitPlate } from "../utils/bus-label";
import {
  hasBooking,
  seatCounts,
  seatLook,
  seatWriteFailureText,
  pruneSelection,
  selectionActions,
  toggleSeat,
  type MapCounts,
  type SeatLook,
} from "../utils/seat-select";
import { BusName } from "./bus-name";
import { CloseIcon } from "./icons";
import { SeatActions, type SeatWrite } from "./seat-actions";
import { SeatLegend, SeatMapGrid } from "./seat-map-grid";
import { PageBox, StatusBadge } from "./trip-parts";

const CHIP = "rounded-full border px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap";

const COUNT_TONE: Record<keyof MapCounts, string> = {
  sold: "border-navy-muted bg-brand-subtle text-brand-subtle-foreground",
  pending: "border-pending bg-pending-subtle text-pending-foreground",
  held: "border-held bg-held-subtle text-held-foreground",
  blocked: "border-divider bg-surface-sunken text-ink-soft",
  free: "border-success-border bg-success-subtle text-success-foreground",
};

const LOOK_TONE: Partial<Record<SeatLook, string>> = {
  booked: COUNT_TONE.sold,
  pending: COUNT_TONE.pending,
};

const COUNT_ORDER: (keyof MapCounts)[] = ["sold", "pending", "held", "blocked", "free"];

/** "‹ เที่ยว 08:00 → 20:00 · จ. 7 ธ.ค. 2569", back to the trip page. */
function BackLink({ tripId, trip }: { tripId: string; trip?: TripOpsView }) {
  const t = useTranslations("trips.seatsPage");
  const locale = useLocale() as Locale;
  return (
    <Link
      href={trip ? `/admin/trips/${encodeURIComponent(tripId)}` : "/admin/trips"}
      data-testid="seats-back"
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-caption font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {trip ? (
        <>
          {t("back", { from: formatTime(trip.departureAt), to: formatTime(trip.arrivalAt) })}
          <span>· {formatTripDate(trip.departureAt, locale)}</span>
        </>
      ) : (
        t("backToList")
      )}
    </Link>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="seats-page-loading">
      <div className="h-8 w-64 animate-pulse rounded-field bg-divider/60" />
      <div className="h-6 w-80 animate-pulse rounded-field bg-divider/60" />
      <div className="h-96 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function NotFound({ tripId }: { tripId: string }) {
  const t = useTranslations();
  return (
    <div data-testid="trip-not-found" className="flex flex-col gap-4">
      <BackLink tripId={tripId} />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.TRIP_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("trips.seatsPage.notFoundBody")}</p>
      </div>
    </div>
  );
}

function Header({ trip, map }: { trip: TripOpsView; map: AdminSeatMap }) {
  const t = useTranslations("trips.seatsPage");
  const tBus = useTranslations("trips.bus");
  const locale = useLocale() as Locale;
  const buses = useBuses();
  const busType = buses.data?.find((b) => b.plate === trip.busPlate)?.type;
  const { number, province } = splitPlate(trip.busPlate);
  const counts = seatCounts(map);
  return (
    <div className="-mt-2 flex flex-col gap-1">
      <h1 className="text-heading leading-tight font-bold lg:text-title">{t("title")}</h1>
      <p className="text-sm text-muted">
        {routeLabel(trip.origin, trip.destination, locale)}
        {" · "}
        {busType ? (
          <BusName bus={{ plate: trip.busPlate, type: busType, capacity: trip.capacity }} />
        ) : (
          <span>
            <b className="font-bold">{number}</b>
            {province ? <span className="ml-1 text-xs text-faint">{province}</span> : null}
            {" · "}
            {tBus("seats", { count: trip.capacity })}
          </span>
        )}
      </p>
      <ul data-testid="seat-counts" className="mt-1.5 flex flex-wrap gap-1.5">
        {trip.status !== "scheduled" ? (
          <li>
            <StatusBadge trip={trip} />
          </li>
        ) : null}
        {COUNT_ORDER.map((key) => (
          <li key={key} data-count={key} className={cn(CHIP, COUNT_TONE[key])}>
            {t(`counts.${key}`, { count: counts[key] })}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** The booking behind a booked or awaiting-payment seat (S1 side card; below the map on mobile). */
function SeatDetail({ seat, onClose }: { seat: AdminSeat; onClose: () => void }) {
  const t = useTranslations("trips.seatsPage");
  const look = seatLook(seat);
  return (
    <PageBox testId="seat-detail" className="gap-2">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-lead font-semibold">{t("detail.title", { seatNo: seat.seatNo })}</h2>
        <Button
          intent="ghost"
          size="sm"
          aria-label={t("detail.close")}
          className="-mr-2 text-muted"
          onClick={onClose}
        >
          <CloseIcon className="size-4" />
        </Button>
      </div>
      <dl className="grid grid-cols-[90px_minmax(0,1fr)] items-center gap-x-2.5 gap-y-1.5 text-sm">
        <dt className="text-faint">{t("detail.status")}</dt>
        <dd>
          <span className={cn(CHIP, LOOK_TONE[look])}>{t(`look.${look}`)}</span>
        </dd>
        <dt className="text-faint">{t("detail.booking")}</dt>
        <dd data-testid="seat-booking-ref" className="font-bold tracking-wide">
          {seat.bookingReference ?? "-"}
        </dd>
      </dl>
    </PageBox>
  );
}

/**
 * /admin/trips/:tripId/seats (S1–S3): the trip's occupancy map. An Admin picks
 * free seats to block and blocked seats to unblock; a booked or awaiting-payment
 * seat shows its booking. A refused block (a customer took a seat) saves
 * nothing: the page names the seats, clears the selection and reloads the map.
 * A trip that is no longer scheduled shows the map read-only.
 */
export function TripSeatsPage({ tripId }: { tripId: string }) {
  const t = useTranslations("trips.seatsPage");
  const tRoot = useTranslations();
  const tripQuery = useTrip(tripId, { refetchOnWindowFocus: true });
  const seatsQuery = useTripSeats(tripId);
  const blockSeats = useBlockSeats(tripId);
  const unblockSeats = useUnblockSeats(tripId);
  const [selected, setSelected] = useState<ReadonlySet<string>>(() => new Set());
  const [focused, setFocused] = useState<string | null>(null);
  const [failure, setFailure] = useState<unknown>(null);

  const notFound = [tripQuery.error, seatsQuery.error].some(
    (e) => e && parseApiError(e).status === 404,
  );
  if (notFound) return <NotFound tripId={tripId} />;
  if (tripQuery.isPending || seatsQuery.isPending) return <Skeleton />;
  if (!tripQuery.data || !seatsQuery.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink tripId={tripId} trip={tripQuery.data} />
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("loadError")}</span>
            <Button
              intent="outline"
              size="sm"
              onClick={() => {
                void tripQuery.refetch();
                void seatsQuery.refetch();
              }}
            >
              {t("retry")}
            </Button>
          </div>
        </Alert>
      </div>
    );
  }

  const trip = tripQuery.data;
  const map = seatsQuery.data;
  // Drop seats a customer took since the last map (adjusting state while rendering, no effect).
  const pruned = pruneSelection(selected, map);
  if (pruned !== selected) setSelected(pruned);
  const editable = trip.status === "scheduled";
  const actions = selectionActions(selected, map);
  const selectedCount = editable ? actions.block.length + actions.unblock.length : 0;
  const focusedSeat = map.seats.find((s) => s.seatNo === focused && hasBooking(s));
  const busy: SeatWrite | null = blockSeats.isPending
    ? "block"
    : unblockSeats.isPending
      ? "unblock"
      : null;

  const onSeat = (seat: AdminSeat) => {
    if (hasBooking(seat)) {
      setFocused((cur) => (cur === seat.seatNo ? null : seat.seatNo));
      return;
    }
    setSelected((cur) => toggleSeat(cur, seat, editable));
  };

  const onWrite = (kind: SeatWrite, seatNos: string[]) => {
    setFailure(null);
    // Both writes refetch the trip and its map when they settle (useTripWrite).
    (kind === "block" ? blockSeats : unblockSeats).mutate(seatNos, {
      onSuccess: () => {
        setSelected((cur) => new Set([...cur].filter((no) => !seatNos.includes(no))));
      },
      onError: (error) => {
        setSelected(new Set());
        setFailure(error);
      },
    });
  };

  return (
    <div
      data-testid="trip-seats-page"
      className={cn("flex flex-col gap-4 lg:gap-5", selectedCount > 0 && "max-md:pb-24")}
    >
      <BackLink tripId={tripId} trip={trip} />
      <Header trip={trip} map={map} />
      {failure ? (
        <Alert tone="error" data-testid="seats-failure">
          {seatWriteFailureText(failure, tRoot)}
        </Alert>
      ) : null}
      {editable ? null : (
        <Alert tone="info" data-testid="seats-read-only">
          {t("readOnly")}
        </Alert>
      )}
      <div className="grid items-start gap-3 md:grid-cols-[1.3fr_1fr]">
        <PageBox className="items-center gap-3 overflow-x-auto max-md:px-3">
          <SeatMapGrid
            map={map}
            selected={selected}
            editable={editable}
            focused={focusedSeat?.seatNo ?? null}
            onSeat={onSeat}
          />
          <div className="self-stretch">
            <SeatLegend />
          </div>
        </PageBox>
        <div className="flex flex-col gap-3">
          {editable ? (
            <SeatActions
              block={actions.block}
              unblock={actions.unblock}
              busy={busy}
              onWrite={onWrite}
              onClear={() => {
                setSelected(new Set());
              }}
            />
          ) : null}
          {focusedSeat ? (
            <SeatDetail
              seat={focusedSeat}
              onClose={() => {
                setFocused(null);
              }}
            />
          ) : null}
        </div>
      </div>
    </div>
  );
}
