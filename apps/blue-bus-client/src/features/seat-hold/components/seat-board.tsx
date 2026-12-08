"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { multiplyMoney } from "@/lib/money";
import { cn } from "@/lib/utils";
import type { Seat, SeatMap as SeatMapData } from "../types";
import { MAX_SEATS_PER_BOOKING, type Selection } from "../utils/selection";
import { HoldNotices, type HoldNoticesProps } from "./hold-notices";
import { SeatLegend } from "./seat-legend";
import { SeatMap } from "./seat-map";
import type { LegTone } from "@/components/leg-chip";
import { money, TripDetails, TripInfoCard } from "./seat-page-parts";

/** Desktop summary card: picked seats as chips, the line item and the total. */
export function SelectionSummary({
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

export function ClosedNotice() {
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

/** What a round trip's leg puts on the board instead of the one-way pieces. */
export interface RoundTripBoardSlots {
  /** The leg's chip on the mobile trip card. */
  leg: { label: string; tone: LegTone };
  /** This leg's seat cap (the return: the outbound count). */
  max: number;
  /** The hint at the cap. */
  fullText: string;
  /** Notices above the map (return count, taken seats). */
  notice: ReactNode;
  /** Replaces the trip details and the one-leg summary in the aside. */
  summary: ReactNode;
  /** Replaces the bar's content (both legs' summary, the CTA, the note). */
  footer: ReactNode;
  /** The leg's tabpanel ids: the map column is the panel of the active tab. */
  panel: { id: string; labelledBy: string };
}

/**
 * The round-trip page's grid, mounted in every state so the leg tabs keep
 * their place and focus: the tabs (row 1) over the leg's map column, the
 * aside spanning rows 1-2 beside them and the CTA under it. Row 1 is
 * `min-content` so the taller aside grows row 2, never the tabs' row.
 */
export const ROUND_BOARD_GRID =
  "flex flex-col gap-3 lg:grid lg:grid-cols-[auto_26.25rem] lg:grid-rows-[min-content_auto_1fr] lg:items-start lg:gap-x-10 lg:gap-y-3.5";

/** Where a round trip's leg tabs and a leg's non-board state (loading, error, 404) sit in that grid. */
export const ROUND_TABS_CELL = "lg:col-start-1 lg:row-start-1";
export const ROUND_STATE_CELL = "flex flex-col lg:col-start-1 lg:row-start-2";

export interface SeatBoardProps {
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
  /** A round trip's leg; one-way leaves it out and renders as it always has. */
  round?: RoundTripBoardSlots;
}

/**
 * The loaded screen. Mobile is one column (trip card, notices, legend, map)
 * over a fixed bottom bar. From lg it is a grid: the map on the left, the
 * aside (notices, trip, summary, legend) and the CTA on the right.
 *
 * A round trip's leg has no box of its own (`contents`): its pieces sit in
 * the page's `ROUND_BOARD_GRID`, under the leg tabs in the left column, so the
 * aside starts level with the tabs (R10).
 */
export function SeatBoard({
  map,
  own,
  selection,
  lost,
  fullTaps,
  notices,
  busy,
  onToggle,
  onContinue,
  round,
}: SeatBoardProps) {
  const t = useTranslations("seats");
  const tHold = useTranslations("hold");
  const count = selection.seatNos.length;
  const max = round?.max ?? MAX_SEATS_PER_BOOKING;
  // The number of seats picked is the passenger count: 1 to 6.
  const canContinue = map.bookable && count >= 1 && !busy;
  const full = count >= max;
  const hintRef = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    if (fullTaps > 0) hintRef.current?.scrollIntoView({ block: "center", behavior: "smooth" });
  }, [fullTaps]);
  let ctaLabel = t("continue");
  if (!map.bookable) ctaLabel = t("closedCta");
  else if (notices.mine) ctaLabel = tHold("useSeats");
  const total = money(multiplyMoney(map.trip.price, count));

  return (
    <div
      className={
        round
          ? "contents"
          : "flex flex-col gap-3 lg:grid lg:grid-cols-[auto_26.25rem] lg:grid-rows-[auto_1fr] lg:items-start lg:gap-x-10 lg:gap-y-3.5"
      }
    >
      <TripInfoCard map={map} leg={round?.leg} />

      <aside
        aria-label={t("summaryLabel")}
        className={cn(
          "flex flex-col gap-3 lg:col-start-2 lg:row-start-1 lg:gap-3.5",
          round && "lg:row-span-2",
        )}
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
        {round ? (
          round.summary
        ) : (
          <>
            <TripDetails map={map} />
            <SelectionSummary map={map} selection={selection} total={total} />
          </>
        )}
        <SeatLegend />
      </aside>

      <div
        role={round ? "tabpanel" : undefined}
        id={round?.panel.id}
        aria-labelledby={round?.panel.labelledBy}
        className={cn(
          "flex flex-col gap-3 lg:col-start-1 lg:row-span-2",
          round ? "lg:row-start-2" : "lg:row-start-1",
        )}
      >
        {round?.notice}
        <SeatMap map={map} selected={selection.seatNos} own={own} max={max} onToggle={onToggle} />
        <p
          ref={hintRef}
          role="status"
          data-testid="seat-full-hint"
          className="min-h-5 text-center text-caption text-muted"
        >
          {full ? (
            <span key={fullTaps} className={cn(fullTaps > 0 && "font-semibold text-ink")}>
              {round?.fullText ?? t("fullHint", { max: MAX_SEATS_PER_BOOKING })}
            </span>
          ) : null}
        </p>
      </div>

      <div
        className={cn(
          "fixed inset-x-0 bottom-0 z-10 flex items-center gap-3 border-t border-line bg-surface px-5 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))] shadow-bar lg:static lg:z-auto lg:col-start-2 lg:flex-col lg:items-stretch lg:gap-3.5 lg:border-0 lg:bg-transparent lg:p-0 lg:pb-0 lg:shadow-none",
          round ? "lg:row-start-3" : "lg:row-start-2",
        )}
      >
        {round ? (
          round.footer
        ) : (
          <>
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
          </>
        )}
      </div>
    </div>
  );
}
