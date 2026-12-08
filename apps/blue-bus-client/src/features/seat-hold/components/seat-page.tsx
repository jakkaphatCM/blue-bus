"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useEffect, useRef, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { bangkokDateKey, dayOffset, formatClock, formatTripDate } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { multiplyMoney } from "@/lib/money";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import { useLiveSeatMap } from "../hooks/use-live-seat-map";
import { useSeatHoldFlow } from "../hooks/use-seat-hold-flow";
import { useSeatSelection } from "../hooks/use-seat-selection";
import type { Seat, SeatMap as SeatMapData } from "../types";
import { MAX_SEATS_PER_BOOKING, type Selection } from "../utils/selection";
import { HoldNotices, type HoldNoticesProps } from "./hold-notices";
import { ReplaceBookingSheet } from "./replace-booking-sheet";
import { SeatLegend } from "./seat-legend";
import { SeatMap } from "./seat-map";
import { StreamBanner } from "./stream-banner";

const NO_SEATS: ReadonlySet<string> = new Set();

function money(amount: string): string {
  return formatCurrency(Number(amount));
}

/** Back to the search this trip came from, or to the blank search. */
function backHref(map: SeatMapData | undefined): string {
  if (!map) return "/trips";
  const q = new URLSearchParams({
    from: map.trip.origin.id,
    to: map.trip.destination.id,
    date: bangkokDateKey(new Date(map.trip.departureAt)),
  });
  return `/trips?${q.toString()}`;
}

function ChevronLeft({ className }: { className: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M15 18l-6-6 6-6" />
    </svg>
  );
}

/** Mobile: the page's own title bar under the site header. */
function MobileTitleBar({ href }: { href: string }) {
  const t = useTranslations("seats");
  return (
    <div className="flex h-header flex-none items-center gap-1 border-b border-line bg-surface pr-3 pl-1 lg:hidden">
      <Link
        href={href}
        aria-label={t("back")}
        className="flex size-touch items-center justify-center text-ink hover:text-ink"
      >
        <ChevronLeft className="size-5.5" />
      </Link>
      <h1 className="text-lg font-bold">{t("title")}</h1>
      <span className="ml-auto text-caption text-muted">
        {t("maxHint", { max: MAX_SEATS_PER_BOOKING })}
      </span>
    </div>
  );
}

/** Desktop: back button, title and the per-booking cap above the board. */
function DesktopHeading({ href }: { href: string }) {
  const t = useTranslations("seats");
  return (
    <div className="hidden items-center gap-3 lg:flex">
      <Link
        href={href}
        aria-label={t("back")}
        className="flex size-touch items-center justify-center rounded-field border border-divider bg-surface text-ink hover:text-ink"
      >
        <ChevronLeft className="size-5" />
      </Link>
      <div className="flex flex-col">
        <h1 className="text-2xl font-bold">{t("title")}</h1>
        <span className="text-sm text-muted">{t("maxHint", { max: MAX_SEATS_PER_BOOKING })}</span>
      </div>
    </div>
  );
}

function BusTypeBadge({ map }: { map: SeatMapData }) {
  const tType = useTranslations("common.busType");
  return (
    <span
      className={cn(
        "rounded-full px-2 py-0.5 text-xs font-semibold",
        map.trip.busType === "vip"
          ? "bg-navy text-navy-foreground"
          : "bg-brand-subtle text-brand-subtle-foreground",
      )}
    >
      {tType(map.trip.busType)}
    </span>
  );
}

/** Mobile trip card: times, price per seat, route, date and bus. */
function TripInfoCard({ map }: { map: SeatMapData }) {
  const t = useTranslations("seats");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const { trip } = map;
  const days = dayOffset(trip.departureAt, trip.arrivalAt);
  return (
    <section
      aria-label={t("tripInfo")}
      className="flex flex-col gap-1 rounded-card border border-line bg-surface px-3.5 py-3 lg:hidden"
    >
      <div className="flex items-baseline justify-between gap-2">
        <span className="text-base font-bold tabular-nums">
          {formatClock(trip.departureAt, locale)} → {formatClock(trip.arrivalAt, locale)}
          {days > 0 ? (
            <span className="ml-1 text-xs font-medium text-muted">{t("nextDay", { days })}</span>
          ) : null}
        </span>
        <span className="text-sm font-semibold text-brand-subtle-foreground">
          {money(trip.price)} <span className="font-normal text-muted">{t("perSeat")}</span>
        </span>
      </div>
      <span className="text-sm">
        {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
      </span>
      <span className="text-caption text-muted">
        {formatTripDate(trip.departureAt, locale)} ·{" "}
        {t("busSeats", { type: tType(trip.busType), capacity: trip.capacity })}
      </span>
    </section>
  );
}

/** Desktop trip card in the aside: route, departure, arrival, bus. */
function TripDetails({ map }: { map: SeatMapData }) {
  const t = useTranslations("seats");
  const locale = useTimeLocale();
  const { trip } = map;
  const left = map.seats.filter((s) => s.status === "available").length;
  const when = (iso: string) => `${formatTripDate(iso, locale)} · ${formatClock(iso, locale)}`;
  return (
    <section
      aria-label={t("tripInfo")}
      className="hidden flex-col gap-2.5 rounded-card border border-line bg-surface px-5 py-4 lg:flex"
    >
      <div className="flex items-start gap-2.5">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-5.5 mt-0.5 flex-none text-brand"
        >
          <rect x="4" y="3" width="16" height="14" rx="3" />
          <path d="M4 11h16" />
          <circle cx="8" cy="20" r="1.5" />
          <circle cx="16" cy="20" r="1.5" />
        </svg>
        <span className="text-[1.0625rem] leading-snug font-semibold">
          {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
        </span>
      </div>
      <div className="h-px bg-line" />
      <dl className="grid grid-cols-[6rem_1fr] gap-y-1.5 text-sm">
        <dt className="text-muted">{t("depart")}</dt>
        <dd className="text-right tabular-nums">{when(trip.departureAt)}</dd>
        <dt className="text-muted">{t("arrive")}</dt>
        <dd className="text-right tabular-nums">{when(trip.arrivalAt)}</dd>
        <dt className="text-muted">{t("bus")}</dt>
        <dd className="text-right">
          <BusTypeBadge map={map} /> {t("busDetail", { capacity: trip.capacity, left })}
        </dd>
      </dl>
    </section>
  );
}

/** Desktop summary card: picked seats as chips, the line item and the total. */
function SelectionSummary({
  map,
  selection,
  total,
}: {
  map: SeatMapData;
  selection: Selection;
  total: string;
}) {
  const t = useTranslations("seats");
  const count = selection.seatNos.length;
  return (
    <section
      aria-label={t("summaryLabel")}
      className="hidden flex-col gap-2.5 rounded-card border border-line bg-surface px-5 py-4 lg:flex"
    >
      <div className="flex min-h-7.5 items-center justify-between gap-3">
        <span className="text-sm text-muted">{t("summaryTitle", { count })}</span>
        <span className="flex flex-wrap justify-end gap-1.5">
          {count === 0 ? (
            <span className="text-sm text-muted">{t("noneSelected")}</span>
          ) : (
            selection.seatNos.map((n) => (
              <span
                key={n}
                className="rounded-lg bg-brand-subtle px-2.5 py-1 text-sm font-semibold text-brand-subtle-foreground"
              >
                {n}
              </span>
            ))
          )}
        </span>
      </div>
      <div className="flex justify-between text-sm text-muted">
        <span>{t("lineItem", { count, price: money(map.trip.price) })}</span>
        <span className="tabular-nums">{total}</span>
      </div>
      <div className="h-px bg-line" />
      <div className="flex items-baseline justify-between">
        <span className="text-lead font-semibold">{t("total")}</span>
        <span className="text-heading font-bold tabular-nums">{total}</span>
      </div>
    </section>
  );
}

function ClosedNotice() {
  const t = useTranslations("seats");
  return (
    <div
      role="status"
      data-testid="trip-closed-banner"
      className="flex items-start gap-2.5 rounded-field border border-divider bg-neutral-subtle px-3 py-2.5 text-sm leading-normal text-neutral-foreground lg:px-3.5 lg:py-3"
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        aria-hidden="true"
        className="size-5 mt-px flex-none"
      >
        <rect x="5" y="11" width="14" height="10" rx="2" />
        <path d="M8 11V8a4 4 0 0 1 8 0v3" />
      </svg>
      <span>{t("closed")}</span>
    </div>
  );
}

interface SeatBoardProps {
  map: SeatMapData;
  own: ReadonlySet<string>;
  selection: Selection;
  lost: string[];
  /** Taps refused at the seat cap; each one re-announces the hint. */
  fullTaps: number;
  notices: HoldNoticesProps;
  /** Continue is waiting (session, hold call, navigation). */
  busy: boolean;
  onToggle: (seat: Seat) => void;
  onContinue: (seatNos: string[]) => void;
}

/**
 * The loaded screen. Mobile is one column (trip card, notices, legend, map)
 * over a fixed bottom bar. From lg it is a grid: the map on the left, the
 * aside (notices, trip, summary, legend) and the CTA on the right.
 */
function SeatBoard({
  map,
  own,
  selection,
  lost,
  fullTaps,
  notices,
  busy,
  onToggle,
  onContinue,
}: SeatBoardProps) {
  const t = useTranslations("seats");
  const tHold = useTranslations("hold");
  const count = selection.seatNos.length;
  // The number of seats picked is the passenger count: 1 to 6.
  const canContinue = map.bookable && count >= 1 && !busy;
  const full = count >= MAX_SEATS_PER_BOOKING;
  const hintRef = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    if (fullTaps > 0) hintRef.current?.scrollIntoView({ block: "center", behavior: "smooth" });
  }, [fullTaps]);
  let ctaLabel = t("continue");
  if (!map.bookable) ctaLabel = t("closedCta");
  else if (notices.mine) ctaLabel = tHold("useSeats");
  const total = money(multiplyMoney(map.trip.price, count));

  return (
    <div className="flex flex-col gap-3 lg:grid lg:grid-cols-[auto_26.25rem] lg:grid-rows-[auto_1fr] lg:items-start lg:gap-x-10 lg:gap-y-3.5">
      <TripInfoCard map={map} />

      <aside
        aria-label={t("summaryLabel")}
        className="flex flex-col gap-3 lg:col-start-2 lg:row-start-1 lg:gap-3.5"
      >
        {lost.length > 0 ? (
          <Alert tone="warn" data-testid="seat-conflict-alert">
            {t.rich("conflict", {
              b: (chunks: ReactNode) => <strong>{chunks}</strong>,
              seats: lost.join(", "),
            })}
          </Alert>
        ) : null}
        {map.bookable ? null : <ClosedNotice />}
        <HoldNotices {...notices} />
        <TripDetails map={map} />
        <SelectionSummary map={map} selection={selection} total={total} />
        <SeatLegend />
      </aside>

      <div className="flex flex-col gap-3 lg:col-start-1 lg:row-span-2 lg:row-start-1">
        <SeatMap map={map} selected={selection.seatNos} own={own} onToggle={onToggle} />
        <p
          ref={hintRef}
          role="status"
          data-testid="seat-full-hint"
          className="min-h-5 text-center text-caption text-muted"
        >
          {full ? (
            <span key={fullTaps} className={cn(fullTaps > 0 && "font-semibold text-ink")}>
              {t("fullHint", { max: MAX_SEATS_PER_BOOKING })}
            </span>
          ) : null}
        </p>
      </div>

      <div className="fixed inset-x-0 bottom-0 z-10 flex items-center gap-3 border-t border-line bg-surface px-5 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))] shadow-bar lg:static lg:z-auto lg:col-start-2 lg:row-start-2 lg:flex-col lg:items-stretch lg:gap-3.5 lg:border-0 lg:bg-transparent lg:p-0 lg:pb-0 lg:shadow-none">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 lg:hidden">
          <span className="truncate text-caption text-muted">
            {t("summaryTitle", { count })}{" "}
            <span className="font-semibold text-ink">{selection.seatNos.join(", ")}</span>
          </span>
          <span className="text-lg font-bold tabular-nums">{total}</span>
        </div>
        <Button
          size="lg"
          data-testid="seat-continue"
          disabled={!canContinue}
          aria-busy={busy}
          onClick={() => {
            onContinue(selection.seatNos);
          }}
          className="flex-none px-5.5 font-semibold disabled:bg-divider disabled:text-neutral-foreground disabled:opacity-100"
        >
          {ctaLabel}
        </Button>
        <p className="hidden text-center text-caption leading-relaxed text-muted lg:block">
          {map.bookable ? t("holdNote") : t("closedNote")}
        </p>
      </div>
    </div>
  );
}

function LoadingState() {
  const t = useTranslations("seats");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="seat-map-loading"
      className="flex flex-col gap-3"
    >
      <span className="sr-only">{t("loading")}</span>
      <div className="h-24 animate-pulse rounded-card border border-line bg-surface lg:hidden" />
      <div className="h-120 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function NotFoundState() {
  const t = useTranslations("seats");
  const { formError } = useErrorText();
  return (
    <div
      data-testid="seat-map-not-found"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center"
    >
      <p className="text-base font-semibold">{formError("TRIP_NOT_FOUND")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("notFoundHint")}</p>
      <Link href="/trips" className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}>
        {t("backToSearch")}
      </Link>
    </div>
  );
}

export interface SeatPageProps {
  tripId: string;
  /** `?seats=` to preselect once (after sign-in), already parsed. */
  initialSeats: string[];
}

/**
 * `/trips/[tripId]/seats`: the live seat map.
 * States: loading (skeleton), not found (404 with a way back), error (retry),
 * empty (no seats laid out), default (the board). Continue holds the seats
 * and moves on to `/hold` (success), or signs the visitor in first; a
 * failed hold shows its alert on the board. With a pending booking, a new
 * pick asks first in the M5 sheet (B6).
 */
export function SeatPage({ tripId, initialSeats }: SeatPageProps) {
  const t = useTranslations("seats");
  const { query, streamState, notFound } = useLiveSeatMap(tripId);
  const map = query.data;
  const flow = useSeatHoldFlow([{ tripId, map }]);
  const { dismiss, submit } = flow;
  const own = flow.ownByLeg[0] ?? NO_SEATS;
  const { selection, lost, fullTaps, toggle, clear } = useSeatSelection({ map, initialSeats, own });
  const href = backHref(map);

  let body: ReactNode;
  if (notFound) {
    body = <NotFoundState />;
  } else if (map) {
    body =
      map.seats.length === 0 ? (
        <p
          data-testid="seat-map-empty"
          className="rounded-card border border-line bg-surface px-4 py-8 text-center text-sm text-muted"
        >
          {t("empty")}
        </p>
      ) : (
        <SeatBoard
          map={map}
          own={own}
          selection={selection}
          lost={lost}
          fullTaps={fullTaps}
          notices={{
            mine: flow.mine,
            failedSeats: flow.failure?.byLeg.flatMap((l) => l.seatNos) ?? [],
            errorCode: flow.failure?.errorCode ?? null,
          }}
          busy={flow.busy}
          onToggle={(seat) => {
            dismiss();
            toggle(seat);
          }}
          onContinue={(seatNos) => {
            // One-way: seats taken at hold time clear the whole pick.
            submit([{ tripId, seatNos }], clear);
          }}
        />
      );
  } else if (query.isError) {
    body = (
      <Alert tone="error" data-testid="seat-map-error" className="items-center">
        <span className="flex flex-wrap items-center justify-between gap-3">
          <span>{t("error")}</span>
          <Button
            intent="outline"
            size="sm"
            data-testid="seat-map-retry"
            onClick={() => void query.refetch()}
          >
            {t("retry")}
          </Button>
        </span>
      </Alert>
    );
  } else {
    body = <LoadingState />;
  }

  return (
    <>
      <MobileTitleBar href={href} />
      {map && !notFound ? (
        <StreamBanner
          state={streamState}
          updatedAt={query.dataUpdatedAt}
          refreshing={query.isFetching}
          onRefresh={() => void query.refetch()}
        />
      ) : null}
      <PageMain className="max-w-none gap-3 px-5 pt-3.5 pb-28 lg:max-w-none lg:items-center lg:gap-4 lg:px-10 lg:py-6">
        <div className="flex w-full flex-col gap-3 lg:w-fit lg:min-w-195 lg:gap-4">
          <DesktopHeading href={href} />
          {body}
        </div>
      </PageMain>
      <ReplaceBookingSheet
        ask={flow.ask}
        bookingSeats={flow.askBookingSeats}
        busy={flow.replacing}
        onConfirm={() => {
          flow.confirmReplace(clear);
        }}
        onClose={flow.closeAsk}
      />
    </>
  );
}
