"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useResultsHref } from "@/hooks/use-results-href";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDay } from "@/lib/bangkok-time";
import { resultsHref } from "@/lib/trip-urls";
import { useLiveSeatMap } from "../hooks/use-live-seat-map";
import { useSeatHoldFlow, type TakenByLeg } from "../hooks/use-seat-hold-flow";
import { useSeatSelection } from "../hooks/use-seat-selection";
import type { Seat, SeatMap as SeatMapData } from "../types";
import {
  fitReturnToOutbound,
  initialTab,
  legTabStates,
  needNotice,
  returnMax,
} from "../utils/round-trip-selection";
import { isSelectable, MAX_SEATS_PER_BOOKING } from "../utils/selection";
import { legPanelId, legTabId, LegTabs, type LegTab } from "./leg-tabs";
import { ReplaceBookingSheet } from "./replace-booking-sheet";
import {
  RoundTripLegsCard,
  RoundTripSeatSummary,
  type RoundTripLegs,
} from "./round-trip-seat-summary";
import { ROUND_BOARD_GRID, ROUND_STATE_CELL, ROUND_TABS_CELL, SeatBoard } from "./seat-board";
import { DesktopHeading, LoadingState, MobileTitleBar, NotFoundState } from "./seat-page-parts";
import { StreamBanner } from "./stream-banner";

const NO_SEATS: ReadonlySet<string> = new Set();

type LiveSeatMap = ReturnType<typeof useLiveSeatMap>;

/**
 * One leg's states: not found (404 with a way back), the map (empty, or the
 * board `children` draws), error (retry) or loading (skeleton).
 */
function LegBody({
  live,
  notFound,
  notFoundHref,
  panel,
  children,
}: {
  live: LiveSeatMap;
  notFound: boolean;
  notFoundHref?: string;
  /** A round trip's leg: a state other than the board is the tabpanel, in the grid's map cell. */
  panel?: { id: string; labelledBy: string };
  children: (map: SeatMapData) => ReactNode;
}) {
  const map = live.query.data;
  const state = (node: ReactNode) =>
    panel ? (
      <div
        role="tabpanel"
        id={panel.id}
        aria-labelledby={panel.labelledBy}
        className={ROUND_STATE_CELL}
      >
        {node}
      </div>
    ) : (
      node
    );
  if (notFound) return state(<NotFoundState href={notFoundHref} />);
  if (map && map.seats.length > 0) return children(map);
  return state(<LegState live={live} empty={map !== undefined} />);
}

/** A leg with no board: no seats, an error (retry) or loading (skeleton). */
function LegState({ live, empty }: { live: LiveSeatMap; empty: boolean }) {
  const t = useTranslations("seats");
  const { query } = live;
  if (empty) {
    return (
      <p
        data-testid="seat-map-empty"
        className="rounded-card border border-line bg-surface px-4 py-8 text-center text-sm text-muted"
      >
        {t("empty")}
      </p>
    );
  }
  if (query.isError) {
    return (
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
  }
  return <LoadingState />;
}

/** The page chrome around the body: title bars, the stream banner, the column. */
function SeatPageFrame({
  href,
  hint,
  live,
  showStream,
  children,
}: {
  href: string;
  hint?: string;
  live: LiveSeatMap;
  showStream: boolean;
  children: ReactNode;
}) {
  return (
    <>
      <MobileTitleBar href={href} />
      {showStream ? (
        <StreamBanner
          state={live.streamState}
          updatedAt={live.query.dataUpdatedAt}
          refreshing={live.query.isFetching}
          onRefresh={() => void live.query.refetch()}
        />
      ) : null}
      <PageMain className="max-w-none gap-3 px-5 pt-3.5 pb-28 lg:max-w-none lg:items-center lg:gap-4 lg:px-10 lg:py-6">
        <div className="flex w-full flex-col gap-3 lg:w-fit lg:min-w-195 lg:gap-4">
          <DesktopHeading href={href} hint={hint} />
          {children}
        </div>
      </PageMain>
    </>
  );
}

/** One leg of the seat page: the trip and the seats to preselect once (`?seats=`, `?returnSeats=`). */
export interface SeatPageLeg {
  tripId: string;
  initialSeats: string[];
}

export interface SeatPageProps {
  /** One leg (one-way), or the outbound then the return (`?return=`). */
  legs: SeatPageLeg[];
}

/**
 * `/trips/[tripId]/seats`: the live seat map, for one leg or, with
 * `?return=`, for both legs of a round trip behind "ขาไป | ขากลับ" tabs.
 * Continue holds the seats (every leg in one call) and moves on to `/hold`,
 * or signs the visitor in first; a failed hold shows its alert on the board.
 * With a pending booking, a new pick asks first in the M5 sheet (B6).
 */
export function SeatPage({ legs }: SeatPageProps) {
  const [outbound, ret] = legs;
  if (!outbound) return null;
  return ret ? (
    <RoundTripSeatPage outbound={outbound} ret={ret} />
  ) : (
    <OneWaySeatPage leg={outbound} />
  );
}

function OneWaySeatPage({ leg: { tripId, initialSeats } }: { leg: SeatPageLeg }) {
  const live = useLiveSeatMap(tripId);
  const map = live.query.data;
  const flow = useSeatHoldFlow([{ tripId, map }]);
  const { dismiss, submit } = flow;
  const own = flow.ownByLeg[0] ?? NO_SEATS;
  const { selection, lost, fullTaps, toggle, clear } = useSeatSelection({ map, initialSeats, own });
  const backHref = useResultsHref(map ? resultsHref(map.trip) : "/trips");

  return (
    <>
      <SeatPageFrame href={backHref} live={live} showStream={map !== undefined && !live.notFound}>
        <LegBody live={live} notFound={live.notFound}>
          {(loaded) => (
            <SeatBoard
              map={loaded}
              own={own}
              selection={selection}
              lost={lost}
              fullTaps={fullTaps}
              notices={{
                mine: flow.mine,
                failedSeats: flow.failure?.byLeg.flatMap((l) => l.seatNos) ?? [],
                errorCode: flow.failure?.errorCode ?? null,
                fieldError: flow.failure?.fieldError ?? null,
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
          )}
        </LegBody>
      </SeatPageFrame>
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

type LegIndex = 0 | 1;

/**
 * The round trip (RT-03, HOLD-07, R8–R11). Both legs keep their live map and
 * stream for the whole page, so a seat taken on the hidden leg is caught at
 * once and flags its tab. The return takes exactly as many seats as the
 * outbound; Continue on the return tab holds both legs in one call.
 */
function RoundTripSeatPage({ outbound, ret }: { outbound: SeatPageLeg; ret: SeatPageLeg }) {
  const t = useTranslations("seats");
  const locale = useTimeLocale();
  // `?return=` naming the outbound itself is not a return trip: 404 there.
  const sameTrip = ret.tripId === outbound.tripId;
  const live0 = useLiveSeatMap(outbound.tripId);
  const live1 = useLiveSeatMap(ret.tripId, { enabled: !sameTrip });
  const map0 = live0.query.data;
  const map1 = sameTrip ? undefined : live1.query.data;
  const shortHref = useResultsHref(map0 && map1 ? resultsHref(map0.trip, map1.trip) : "/trips");
  const bothHref = useResultsHref(
    map0 ? (map1 ? resultsHref(map0.trip, map1.trip) : resultsHref(map0.trip)) : "/trips",
  );
  const outboundHref = useResultsHref(map0 ? resultsHref(map0.trip) : "/trips");
  const notFound: [boolean, boolean] = [live0.notFound, sameTrip || live1.notFound];
  const flow = useSeatHoldFlow([
    { tripId: outbound.tripId, map: map0 },
    { tripId: ret.tripId, map: map1 },
  ]);
  const { dismiss, submit } = flow;
  const own0 = flow.ownByLeg[0] ?? NO_SEATS;
  const own1 = flow.ownByLeg[1] ?? NO_SEATS;
  const sel0 = useSeatSelection({ map: map0, initialSeats: outbound.initialSeats, own: own0 });
  const n = sel0.selection.seatNos.length;
  // Capped at the outbound count (0 asks for the outbound first); from
  // `?seats=` until the outbound selection has synced with its map, and by
  // the outbound's own seats while a late hold is still being preselected.
  const retMax = returnMax({
    synced: sel0.synced,
    count: n,
    initialCount: outbound.initialSeats.length,
    ownCount: own0.size,
  });
  const sel1 = useSeatSelection({
    map: map1,
    initialSeats: ret.initialSeats,
    own: own1,
    max: retMax,
  });
  const k = sel1.selection.seatNos.length;
  const sels = [sel0, sel1] as const;

  const [active, setActive] = useState<LegIndex>(() =>
    initialTab({ seats: outbound.initialSeats, returnSeats: ret.initialSeats }),
  );
  // Full taps counted from when the tab opened, so opening a tab never
  // re-announces (or scrolls to) an older hint.
  const [tapBase, setTapBase] = useState(0);
  const selectTab = (i: LegIndex) => {
    setActive(i);
    setTapBase(sels[i].fullTaps);
  };

  // The user dropped outbound seats below the return count: the return is
  // cleared (RF1). A loss keeps it (Decision 3); see toggleOutbound.
  const [returnCleared, setReturnCleared] = useState(false);
  const toggleOutbound = (seat: Seat) => {
    const from = n;
    const to = sel0.toggle(seat).seatNos.length;
    if (fitReturnToOutbound(sel1.selection, { cause: "toggle", from, to }).cleared) {
      sel1.drop(sel1.selection.seatNos);
      setReturnCleared(true);
    }
  };

  // A leg that closes (TRIP_NOT_BOOKABLE on Continue) opens its tab.
  const bookable: [boolean | undefined, boolean | undefined] = [map0?.bookable, map1?.bookable];
  const [seenBookable, setSeenBookable] = useState(bookable);
  if (bookable[0] !== seenBookable[0] || bookable[1] !== seenBookable[1]) {
    setSeenBookable(bookable);
    const closed = ([0, 1] as const).find((i) => seenBookable[i] === true && bookable[i] === false);
    if (closed !== undefined && closed !== active) selectTab(closed);
  }

  // Seats taken at hold time leave their leg only (Decision 3); the first
  // failing leg's tab opens.
  const onTaken = (byLeg: TakenByLeg) => {
    for (const leg of byLeg) (leg.legIndex === 0 ? sel0 : sel1).drop(leg.seatNos);
    const first = Math.min(...byLeg.map((l) => l.legIndex));
    if (first === 0 || first === 1) selectTab(first);
  };

  // Holds both legs in one call (HOLD-07): no leg is ever held alone.
  const continueBoth = () => {
    submit(
      [
        { tripId: outbound.tripId, seatNos: sel0.selection.seatNos },
        { tripId: ret.tripId, seatNos: sel1.selection.seatNos },
      ],
      onTaken,
    );
  };

  const legName = (i: number) => t(i === 0 ? "round.outbound" : "round.return");
  const summaryLegs: RoundTripLegs = [
    { trip: map0?.trip, seatNos: sel0.selection.seatNos, bookable: map0?.bookable ?? true },
    { trip: map1?.trip, seatNos: sel1.selection.seatNos, bookable: map1?.bookable ?? true },
  ];
  const when = (iso: string) => `${formatTripDay(iso, locale)} ${formatClock(iso, locale)}`;
  const [outTab, retTab] = legTabStates(active, [
    { seatNos: sel0.selection.seatNos, lost: sel0.lost },
    { seatNos: sel1.selection.seatNos, lost: sel1.lost },
  ]);
  const tabs: LegTab[] = [
    {
      label: t("round.tabOutbound", { n: outTab.count }),
      when: map0 ? when(map0.trip.departureAt) : "",
      seats: outTab.seats.join(", "),
      done: outTab.done,
      flagged: outTab.flagged,
    },
    {
      label: retTab.over
        ? t("round.tabReturnSeats", { k: retTab.count })
        : retTab.of > 0
          ? t("round.tabReturn", { k: retTab.count, n: retTab.of })
          : t("round.return"),
      when: map1 ? when(map1.trip.departureAt) : "",
      seats: retTab.seats.join(", "),
      done: retTab.done,
      flagged: retTab.flagged,
    },
  ];

  const taken = flow.failure?.byLeg ?? [];
  const takenAlert =
    taken.length > 0 ? (
      <Alert tone="error" data-testid="hold-failed-alert">
        {taken.map((leg) => (
          <p key={leg.legIndex}>
            {t.rich("round.taken", {
              leg: legName(leg.legIndex),
              seats: leg.seatNos.join(", "),
              b: (chunks: ReactNode) => <strong>{chunks}</strong>,
            })}
          </p>
        ))}
      </Alert>
    ) : null;

  const returnNotice = (map: SeatMapData) => {
    const left = map.seats.filter((s) => isSelectable(s, own1)).length;
    const short = map.bookable && n > 0 && left < n;
    const shortfall = map.bookable && !short ? needNotice(n, k, taken.length > 0) : null;
    return (
      <>
        {returnCleared ? (
          <Alert tone="warn" data-testid="return-cleared">
            {t("round.returnCleared")}
          </Alert>
        ) : null}
        {short && map0 ? (
          <Alert tone="warn" data-testid="return-short">
            {t.rich("round.returnShort", {
              x: left,
              link: (chunks: ReactNode) => (
                <Link href={shortHref} className="font-semibold underline">
                  {chunks}
                </Link>
              ),
            })}
          </Alert>
        ) : null}
        {shortfall ? (
          <Alert tone="info" data-testid="return-need">
            {shortfall.leg === "return"
              ? t("round.need", { k: shortfall.more, n })
              : t("round.needOutbound", { count: shortfall.more, k })}
          </Alert>
        ) : null}
      </>
    );
  };

  const panel = (i: LegIndex) => ({ id: legPanelId(i), labelledBy: legTabId(i) });
  const board = (i: LegIndex) => (map: SeatMapData) => {
    const sel = sels[i];
    return (
      <SeatBoard
        key={i}
        map={map}
        own={i === 0 ? own0 : own1}
        selection={sel.selection}
        lost={sel.lost}
        fullTaps={Math.max(0, sel.fullTaps - tapBase)}
        notices={{
          mine: flow.mine,
          failedSeats: [],
          errorCode: flow.failure?.errorCode ?? null,
          fieldError: flow.failure?.fieldError ?? null,
        }}
        busy={flow.busy}
        onToggle={(seat) => {
          dismiss();
          if (i === 0) {
            toggleOutbound(seat);
          } else {
            setReturnCleared(false);
            sel.toggle(seat);
          }
        }}
        onContinue={continueBoth}
        round={{
          leg: { label: legName(i), tone: i === 0 ? "outbound" : "return" },
          max: i === 0 ? MAX_SEATS_PER_BOOKING : retMax,
          fullText:
            i === 0
              ? t("fullHint", { max: MAX_SEATS_PER_BOOKING })
              : retMax === 0
                ? t("round.pickOutbound")
                : k > n
                  ? "" // The needOutbound alert says it already.
                  : t("round.returnFull", { n: retMax }),
          notice: (
            <>
              {takenAlert}
              {i === 1 ? returnNotice(map) : null}
            </>
          ),
          summary: <RoundTripLegsCard legs={summaryLegs} />,
          panel: panel(i),
          footer: (
            <RoundTripSeatSummary
              legs={summaryLegs}
              activeTab={i}
              busy={flow.busy}
              mine={flow.mine !== null}
              onNext={() => {
                selectTab(1);
                window.scrollTo({ top: 0 });
              }}
              onContinue={continueBoth}
            />
          ),
        }}
      />
    );
  };

  const lives = [live0, live1] as const;
  const activeMap = active === 0 ? map0 : map1;
  const other: LegIndex = active === 0 ? 1 : 0;

  return (
    <>
      <SeatPageFrame
        href={bothHref}
        hint={t("round.maxHint", { max: MAX_SEATS_PER_BOOKING })}
        live={lives[active]}
        showStream={activeMap !== undefined && !notFound[active]}
      >
        {/* One grid in every state, so the tabs never remount (focus stays). */}
        <div data-testid="round-board" className={ROUND_BOARD_GRID}>
          <LegTabs
            active={active}
            tabs={tabs}
            onSelect={(i) => {
              if (i === 0 || i === 1) selectTab(i);
            }}
            className={ROUND_TABS_CELL}
          />
          <LegBody
            live={lives[active]}
            notFound={notFound[active]}
            // The return is gone: back to the outbound's results.
            notFoundHref={active === 1 && map0 ? outboundHref : undefined}
            panel={panel(active)}
          >
            {board(active)}
          </LegBody>
          <div role="tabpanel" id={legPanelId(other)} aria-labelledby={legTabId(other)} hidden />
        </div>
      </SeatPageFrame>
      <ReplaceBookingSheet
        ask={flow.ask}
        bookingSeats={flow.askBookingSeats}
        busy={flow.replacing}
        onConfirm={() => {
          flow.confirmReplace(onTaken);
        }}
        onClose={flow.closeAsk}
      />
    </>
  );
}
