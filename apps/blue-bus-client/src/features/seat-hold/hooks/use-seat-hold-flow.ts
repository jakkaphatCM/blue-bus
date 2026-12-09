"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import { holdKeys, useCreateHold, useCurrentHold } from "@/hooks/use-current-hold";
import { orderKeys, useCurrentOrder } from "@/hooks/use-current-order";
import { parseApiError } from "@/lib/api-error";
import { bookingsByDeparture } from "@/lib/order-bookings";
import { remainingMs } from "@/lib/countdown";
import { orderPayHref } from "@/lib/order-urls";
import type { HoldLegInput, HoldSnapshot } from "@/types/hold";
import { seatMapKeys } from "../api/use-seat-map";
import type { SeatMap } from "../types";
import { classifyHoldError, decideContinue, type LegFieldError } from "../utils/hold-decision";
import {
  currentReservation,
  EXPIRED_HOLD_GRACE_MS,
  ownSeatsFor,
  reservationExpiresAt,
} from "../utils/own-seats";
import { type ReplaceBookingAsk } from "../utils/replace-ask";
import { useHoldCheckpoints } from "./use-hold-checkpoints";
import { useSignedIn } from "./use-signed-in";

const NO_SEATS: ReadonlySet<string> = new Set();

function seatSet(key: string): ReadonlySet<string> {
  return key ? new Set(key.split(",")) : NO_SEATS;
}

/** One leg of the seat page: its trip and its live map (once loaded). */
export interface FlowLeg {
  tripId: string;
  map: SeatMap | undefined;
}

/** The user's live hold on exactly the page's trips, as the seat page shows it (H24). */
export interface MineHold {
  /** The held seats per page leg. */
  seatNosByLeg: string[][];
  /** The whole hold, for the banner's own countdown. */
  snapshot: HoldSnapshot;
}

/** Seats taken at hold time, per leg. */
export type TakenByLeg = { legIndex: number; seatNos: string[] }[];

/** What the last hold call left to say on the board. */
export interface HoldFailureNotice {
  /** The seats taken at hold time, per leg (SEATS_UNAVAILABLE). */
  byLeg: TakenByLeg;
  /** Any other error's code, to translate. */
  errorCode: string | null;
  /** A validation error's field code on one leg, shown instead of the generic text. */
  fieldError: LegFieldError | null;
}

export type { ReplaceBookingAsk };

/**
 * Continue on the seat map (H20, H24) for one or two legs (one-way, or
 * outbound then return). The decisions live in `decideContinue` and
 * `classifyHoldError`; this hook runs their side effects (navigation, query
 * invalidation, the hold call). It also derives the user's own seats per leg
 * from their current hold, or else their pending order; they stay
 * selectable and preselected. `onTaken` lets the page drop (round trip) or
 * clear (one-way) seats a hold call found taken.
 */
export function useSeatHoldFlow(legs: FlowLeg[]) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { known, signedIn } = useSignedIn();
  const holdQuery = useCurrentHold({ enabled: signedIn });
  const orderQuery = useCurrentOrder({ enabled: signedIn });
  const reservation = signedIn ? currentReservation(holdQuery.data, orderQuery.data) : null;
  // Once the reservation is past its deadline plus the grace, ask the API
  // again so the cache stops carrying one that no longer exists.
  const refreshReservation = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: holdKeys.current() });
    void queryClient.invalidateQueries({ queryKey: orderKeys.current() });
  }, [queryClient]);
  const expiresAt = reservation ? reservationExpiresAt(reservation) : null;
  const offset = reservation?.offsetMs ?? 0;
  const checkedAt = useHoldCheckpoints(
    expiresAt,
    offset,
    EXPIRED_HOLD_GRACE_MS,
    refreshReservation,
  );
  const live =
    expiresAt !== null && checkedAt !== null
      ? remainingMs(expiresAt, offset, checkedAt) > 0
      : false;
  // Own while the reservation is live; just after it runs out, only seats the
  // map still shows held (not yet swept). Keyed by content so each leg's Set
  // keeps its identity across renders (the selection hook re-syncs on a new
  // one). A page has one or two legs, so two fixed slots.
  const ownKey = (leg: FlowLeg | undefined) =>
    checkedAt === null || !leg
      ? ""
      : ownSeatsFor(reservation, leg.tripId, leg.map, checkedAt).join(",");
  const ownKey0 = ownKey(legs[0]);
  const ownKey1 = ownKey(legs[1]);
  const own0 = useMemo(() => seatSet(ownKey0), [ownKey0]);
  const own1 = useMemo(() => seatSet(ownKey1), [ownKey1]);
  const twoLegs = legs.length > 1;
  const ownByLeg = useMemo(() => (twoLegs ? [own0, own1] : [own0]), [twoLegs, own0, own1]);

  const liveHold = reservation?.kind === "hold" && live ? reservation.hold : null;
  // Only a hold on exactly the page's trips, in order, is "already yours"
  // here; a one-way hold on the outbound of a round trip is not.
  const mineMatches =
    liveHold !== null &&
    liveHold.legs.length === legs.length &&
    legs.every((leg, i) => liveHold.legs[i]?.trip.id === leg.tripId);
  const mine: MineHold | null =
    liveHold && mineMatches && holdQuery.data
      ? {
          seatNosByLeg: liveHold.legs.map((l) => l.seatNos),
          snapshot: holdQuery.data,
        }
      : null;
  // A pending order only stands in the way while it is live; past its
  // deadline the API replaces it without asking.
  const pendingOrder = reservation?.kind === "order" && live ? reservation.order : null;

  const create = useCreateHold();
  const [failure, setFailure] = useState<HoldFailureNotice | null>(null);
  const [ask, setAsk] = useState<ReplaceBookingAsk | null>(null);

  const dismiss = useCallback(() => {
    setFailure(null);
  }, []);

  const hold = useCallback(
    (picks: HoldLegInput[], onTaken: (byLeg: TakenByLeg) => void, replaceOrderId?: string) => {
      dismiss();
      const invalidateMap = (legIndex: number) => {
        const tripId = picks[legIndex]?.tripId;
        if (tripId) void queryClient.invalidateQueries({ queryKey: seatMapKeys.detail(tripId) });
      };
      create.mutate(replaceOrderId ? { legs: picks, replaceOrderId } : { legs: picks }, {
        onSuccess: () => {
          setAsk(null);
          router.push("/hold");
        },
        onError: (error) => {
          setAsk(null);
          const result = classifyHoldError(parseApiError(error), picks);
          switch (result.kind) {
            case "paymentInProgress":
            case "pendingBooking":
              // P4: its payment awaits a result, so it cannot be replaced.
              // B6: this page did not know about the order (another tab, a
              // stale cache). Either way learn it, then ask.
              void queryClient.invalidateQueries({ queryKey: orderKeys.current() });
              setAsk(result.ask);
              break;
            case "seatsTaken":
              for (const leg of result.byLeg) invalidateMap(leg.legIndex);
              onTaken(result.byLeg);
              setFailure({ byLeg: result.byLeg, errorCode: null, fieldError: null });
              break;
            case "notBookable":
              // The reloaded map is not bookable and shows the closed state.
              invalidateMap(result.legIndex);
              break;
            case "other":
              setFailure({ byLeg: [], errorCode: result.code, fieldError: result.field });
              break;
          }
        },
      });
    },
    [create, dismiss, queryClient, router],
  );

  const submit = useCallback(
    (picks: HoldLegInput[], onTaken: (byLeg: TakenByLeg) => void) => {
      const decision = decideContinue({
        known,
        signedIn,
        busy: create.isPending,
        picks,
        liveHold,
        ownByLeg,
        pendingOrder,
      });
      switch (decision.kind) {
        case "wait":
          return;
        case "signIn":
          router.push(decision.href);
          return;
        case "toHold":
          // Same seats as the live hold: nothing to hold again.
          router.push("/hold");
          return;
        case "toOrder":
          // Exactly the order's seats: go back to paying it, no new hold.
          router.push(orderPayHref(decision.orderId));
          return;
        case "askReplace":
          dismiss();
          setAsk(decision.ask);
          return;
        case "hold":
          hold(picks, onTaken);
      }
    },
    [known, signedIn, create.isPending, liveHold, ownByLeg, pendingOrder, router, dismiss, hold],
  );

  /** Consent given in the sheet: cancel the order and hold the picked seats. */
  const confirmReplace = useCallback(
    (onTaken: (byLeg: TakenByLeg) => void) => {
      if (!ask || ask.waitingPayment || create.isPending) return;
      hold(ask.picks, onTaken, ask.orderId);
    },
    [ask, create.isPending, hold],
  );

  const closeAsk = useCallback(() => {
    setAsk(null);
  }, []);

  // The order's seats per booking (departure order) for the sheet's copy,
  // when the cache knows them.
  const cachedOrder = orderQuery.data?.order;
  const askBookingSeats =
    ask && cachedOrder?.id === ask.orderId
      ? bookingsByDeparture(cachedOrder).map((b) => b.seats.map((s) => s.seatNo))
      : null;

  return {
    /** The user's own seats per page leg (from the live hold or pending order). */
    ownByLeg,
    mine,
    failure,
    /** Continue is waiting for the session, the hold call or the navigation. */
    busy: !known || create.isPending || create.isSuccess,
    submit,
    dismiss,
    /** The B6 question, while it is open. */
    ask,
    askBookingSeats,
    /** The confirm call is running (the sheet's button waits). */
    replacing: create.isPending && ask !== null,
    confirmReplace,
    closeAsk,
  };
}
