"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDate } from "@/lib/bangkok-time";
import { multiplyMoney } from "@/lib/money";
import { stationLabel } from "@/lib/station-name";
import type { TripSummary } from "@/types/trip";
import { legsTotal } from "../utils/round-trip-selection";
import { LegChip, type LegTone } from "@/components/leg-chip";
import { money } from "./seat-page-parts";

/** One leg as the round-trip summary needs it; `trip` is absent until its map loads. */
export interface RoundTripLegSummary {
  trip: TripSummary | undefined;
  seatNos: string[];
  bookable: boolean;
}

export type RoundTripLegs = [RoundTripLegSummary, RoundTripLegSummary];

const TONES: [LegTone, LegTone] = ["outbound", "return"];

type Cta =
  | { kind: "next"; enabled: boolean }
  | { kind: "closed" }
  | { kind: "pickOutbound" }
  | { kind: "more"; k: number }
  | { kind: "moreOutbound"; count: number }
  | { kind: "continue"; enabled: boolean };

/**
 * The CTA (R8, R9): the outbound tab moves on to the return and holds
 * nothing; the return tab waits until it has as many seats as the outbound,
 * then holds both legs. A closed leg on the way shows the closed label. A
 * loss on the outbound can leave the return with more seats (Decision 3):
 * the return tab then waits for more outbound seats, so counts never differ.
 */
function ctaFor(legs: RoundTripLegs, activeTab: 0 | 1, busy: boolean): Cta {
  const [out, ret] = legs;
  const n = out.seatNos.length;
  const k = ret.seatNos.length;
  if (!legs[activeTab].bookable) return { kind: "closed" };
  if (activeTab === 0) return { kind: "next", enabled: n >= 1 };
  if (!out.bookable) return { kind: "closed" };
  if (k > n) return { kind: "moreOutbound", count: k - n };
  if (n === 0) return { kind: "pickOutbound" };
  if (k < n) return { kind: "more", k: n - k };
  return { kind: "continue", enabled: !busy };
}

/** The running total: each leg's price times the seats picked on it. */
function totalOf(legs: RoundTripLegs): string {
  return money(
    legsTotal(
      legs.flatMap((l) => (l.trip ? [{ price: l.trip.price, count: l.seatNos.length }] : [])),
    ),
  );
}

export interface RoundTripSeatSummaryProps {
  legs: RoundTripLegs;
  activeTab: 0 | 1;
  /** Continue is waiting (session, hold call, navigation). */
  busy: boolean;
  /** The user already holds exactly these legs: the CTA reuses the hold's wording. */
  mine: boolean;
  /** Outbound tab: switch to the return. */
  onNext: () => void;
  /** Return tab with every seat picked: hold both legs. */
  onContinue: () => void;
}

/**
 * The bottom bar's content on a round trip (R8, R9; the CTA and its note
 * from lg, R10): "ขาไป N ที่ · ขากลับ k/N", the total over both legs, and
 * the CTA. One-way keeps its own bar.
 */
export function RoundTripSeatSummary({
  legs,
  activeTab,
  busy,
  mine,
  onNext,
  onContinue,
}: RoundTripSeatSummaryProps) {
  const t = useTranslations("seats");
  const tHold = useTranslations("hold");
  const [out, ret] = legs;
  const n = out.seatNos.length;
  const k = ret.seatNos.length;
  const seatsOf = (i: 0 | 1) =>
    activeTab === i && legs[i].seatNos.length > 0 ? ` (${legs[i].seatNos.join(", ")})` : "";
  const cta = ctaFor(legs, activeTab, busy);
  let label: string;
  let enabled = false;
  switch (cta.kind) {
    case "next":
      label = t("round.next");
      enabled = cta.enabled;
      break;
    case "closed":
      label = t("closedCta");
      break;
    case "pickOutbound":
      label = t("round.pickOutbound");
      break;
    case "more":
      label = t("round.more", { k: cta.k });
      break;
    case "moreOutbound":
      label = t("round.moreOutbound", { count: cta.count });
      break;
    case "continue":
      label = mine ? tHold("useSeats") : t("continue");
      enabled = cta.enabled;
      break;
  }
  const isNext = activeTab === 0;

  return (
    <div data-testid="round-trip-seat-summary" className="contents">
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 lg:hidden">
        <span className="truncate text-caption text-muted">
          {t(k > n ? "round.barOver" : "round.bar", {
            n,
            k,
            outSeats: seatsOf(0),
            retSeats: seatsOf(1),
          })}
        </span>
        <span className="text-lg font-bold tabular-nums">{totalOf(legs)}</span>
      </div>
      <Button
        size="lg"
        data-testid={isNext ? "seat-next-leg" : "seat-continue"}
        disabled={!enabled}
        aria-busy={isNext ? undefined : busy}
        onClick={isNext ? onNext : onContinue}
        className="flex-none px-5.5 font-semibold disabled:bg-divider disabled:text-neutral-foreground disabled:opacity-100"
      >
        {label}
      </Button>
      <p className="hidden text-center text-caption leading-relaxed text-muted lg:block">
        {legs[activeTab].bookable ? t("round.holdNote") : t("closedNote")}
      </p>
    </div>
  );
}

/**
 * Desktop aside on a round trip (R10): both legs (chip, route, departure,
 * arrival, seats), then a line item per leg and the total.
 */
export function RoundTripLegsCard({ legs }: { legs: RoundTripLegs }) {
  const t = useTranslations("seats");
  const locale = useTimeLocale();
  const n = legs[0].seatNos.length;
  const k = legs[1].seatNos.length;
  const when = (iso: string) => `${formatTripDate(iso, locale)} · ${formatClock(iso, locale)}`;
  const legLabel = (i: 0 | 1) => t(i === 0 ? "round.outbound" : "round.return");

  return (
    <>
      <section
        aria-label={t("tripInfo")}
        data-testid="round-trip-legs"
        className="hidden flex-col gap-2.5 rounded-card border border-line bg-surface px-5 py-4 lg:flex"
      >
        {legs.map((leg, i) => {
          const idx = i as 0 | 1;
          return (
            <div key={TONES[idx]} className="flex flex-col gap-2.5">
              {idx === 1 ? <div className="h-px bg-line" /> : null}
              <div className="flex flex-wrap items-center gap-2">
                <LegChip tone={TONES[idx]}>{legLabel(idx)}</LegChip>
                {leg.trip ? (
                  <span className="text-sm leading-snug font-semibold">
                    {stationLabel(leg.trip.origin, locale)} →{" "}
                    {stationLabel(leg.trip.destination, locale)}
                  </span>
                ) : null}
              </div>
              {leg.trip ? (
                <dl className="grid grid-cols-[6rem_1fr] gap-y-1.5 text-sm">
                  <dt className="text-muted">{t("depart")}</dt>
                  <dd className="text-right tabular-nums">{when(leg.trip.departureAt)}</dd>
                  <dt className="text-muted">{t("arrive")}</dt>
                  <dd className="text-right tabular-nums">{when(leg.trip.arrivalAt)}</dd>
                  <dt className="text-muted">{t("round.seatsLabel")}</dt>
                  <dd className="text-right">
                    {leg.seatNos.length > 0 ? (
                      <strong className="font-semibold">{leg.seatNos.join(", ")}</strong>
                    ) : (
                      <span className="text-muted">{t("noneSelected")}</span>
                    )}
                    {(idx === 1 && n > 0 && k < n) || (idx === 0 && k > n) ? (
                      <span className="text-muted">
                        {" "}
                        · {t("round.more", { k: Math.abs(n - k) })}
                      </span>
                    ) : null}
                  </dd>
                </dl>
              ) : null}
            </div>
          );
        })}
      </section>
      <section
        aria-label={t("summaryLabel")}
        className="hidden flex-col gap-2.5 rounded-card border border-line bg-surface px-5 py-4 lg:flex"
      >
        {legs.map((leg, i) => {
          const idx = i as 0 | 1;
          if (!leg.trip) return null;
          const count = leg.seatNos.length;
          return (
            <div key={TONES[idx]} className="flex justify-between text-sm text-muted">
              <span>
                {t("round.lineItem", { leg: legLabel(idx), count, price: money(leg.trip.price) })}
              </span>
              <span className="tabular-nums">{money(multiplyMoney(leg.trip.price, count))}</span>
            </div>
          );
        })}
        <div className="h-px bg-line" />
        <div className="flex items-baseline justify-between">
          <span className="text-lead font-semibold">{t("total")}</span>
          <span className="text-heading font-bold tabular-nums">{totalOf(legs)}</span>
        </div>
      </section>
    </>
  );
}
