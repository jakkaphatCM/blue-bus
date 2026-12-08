"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import { bookingKeys, useCurrentBooking } from "@/hooks/use-current-booking";
import { holdKeys, useCreateHold, useCurrentHold } from "@/hooks/use-current-hold";
import {
  parseApiError,
  paymentInProgressFrom,
  pendingBookingFrom,
  unavailableSeatsFrom,
} from "@/lib/api-error";
import { remainingMs } from "@/lib/countdown";
import type { HoldSnapshot } from "@/types/hold";
import { seatMapKeys } from "../api/use-seat-map";
import { bookingHref } from "../utils/booking-href";
import { paymentInProgressAsk, replaceAskFor, type ReplaceBookingAsk } from "../utils/replace-ask";
import { signInForSeatsHref } from "../utils/seat-params";
import type { SeatMap } from "../types";
import {
  currentReservation,
  EXPIRED_HOLD_GRACE_MS,
  ownSeatsFor,
  reservationExpiresAt,
  reservationSeats,
} from "../utils/own-seats";
import { useHoldCheckpoints } from "./use-hold-checkpoints";
import { useSignedIn } from "./use-signed-in";

const NO_SEATS: ReadonlySet<string> = new Set();

function sameSeats(a: readonly string[], b: ReadonlySet<string>): boolean {
  return a.length === b.size && a.every((n) => b.has(n));
}

/** The user's live hold on this trip, as the seat page shows it (H24). */
export interface MineHold {
  seatNos: string[];
  /** The whole hold, for the banner's own countdown. */
  snapshot: HoldSnapshot;
}

export type { ReplaceBookingAsk };

/**
 * Continue on the seat map (H20, H24): a signed-out visitor goes to sign-in
 * and comes back to the same seats; a signed-in user holds the seats and
 * moves on to `/hold`. Also derives the user's own seats on this trip from
 * their current hold, or else their pending booking; they stay selectable
 * and preselected. Picking exactly a live pending booking's seats goes back
 * to that booking; any other pick asks first, because the new hold cancels
 * the booking (B2, B6).
 */
export function useSeatHoldFlow(tripId: string, map: SeatMap | undefined) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { known, signedIn } = useSignedIn();
  const holdQuery = useCurrentHold({ enabled: signedIn });
  const bookingQuery = useCurrentBooking({ enabled: signedIn });
  const reservation = signedIn ? currentReservation(holdQuery.data, bookingQuery.data) : null;
  // Once the reservation is past its deadline plus the grace, ask the API
  // again so the cache stops carrying one that no longer exists.
  const refreshReservation = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: holdKeys.current() });
    void queryClient.invalidateQueries({ queryKey: bookingKeys.current() });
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
  // map still shows held (not yet swept). Keyed by content so the Set keeps
  // its identity across renders (the selection hook re-syncs on a new one).
  const ownKey =
    checkedAt === null ? "" : ownSeatsFor(reservation, tripId, map, checkedAt).join(",");
  const own = useMemo(() => (ownKey ? new Set(ownKey.split(",")) : NO_SEATS), [ownKey]);
  const holdSeats = reservation?.kind === "hold" ? reservationSeats(reservation, tripId) : [];
  const mine: MineHold | null =
    live && holdSeats.length > 0 && holdQuery.data
      ? { seatNos: holdSeats, snapshot: holdQuery.data }
      : null;
  // A pending booking only stands in the way while it is live; past its
  // deadline the API replaces it without asking.
  const pendingBooking = reservation?.kind === "booking" && live ? reservation.booking : null;

  const create = useCreateHold();
  const [failedSeats, setFailedSeats] = useState<string[]>([]);
  const [errorCode, setErrorCode] = useState<string | null>(null);
  const [ask, setAsk] = useState<ReplaceBookingAsk | null>(null);

  const dismiss = useCallback(() => {
    setFailedSeats([]);
    setErrorCode(null);
  }, []);

  const hold = useCallback(
    (seatNos: string[], clearSelection: () => void, replaceBookingId?: string) => {
      dismiss();
      create.mutate(
        replaceBookingId
          ? { legs: [{ tripId, seatNos }], replaceBookingId }
          : { legs: [{ tripId, seatNos }] },
        {
          onSuccess: () => {
            setAsk(null);
            router.push("/hold");
          },
          onError: (error) => {
            setAsk(null);
            const apiError = parseApiError(error);
            const pending = pendingBookingFrom(apiError);
            const inProgress = paymentInProgressFrom(apiError);
            if (inProgress) {
              // P4: its payment awaits a result, so it cannot be replaced.
              void queryClient.invalidateQueries({ queryKey: bookingKeys.current() });
              setAsk(paymentInProgressAsk(inProgress, seatNos));
            } else if (pending) {
              // This page did not know about the booking (another tab, a
              // stale cache): learn it, then ask.
              void queryClient.invalidateQueries({ queryKey: bookingKeys.current() });
              setAsk({ ...pending, seatNos, waitingPayment: false });
            } else if (apiError.code === "SEATS_UNAVAILABLE") {
              void queryClient.invalidateQueries({ queryKey: seatMapKeys.detail(tripId) });
              clearSelection();
              const taken = unavailableSeatsFrom(apiError);
              setFailedSeats(taken.length > 0 ? taken : seatNos);
            } else if (apiError.code === "TRIP_NOT_BOOKABLE") {
              // The reloaded map is not bookable and shows the closed state.
              void queryClient.invalidateQueries({ queryKey: seatMapKeys.detail(tripId) });
            } else {
              setErrorCode(apiError.code);
            }
          },
        },
      );
    },
    [create, dismiss, queryClient, router, tripId],
  );

  const submit = useCallback(
    (seatNos: string[], clearSelection: () => void) => {
      if (!known || create.isPending) return;
      if (!signedIn) {
        router.push(signInForSeatsHref(tripId, seatNos));
        return;
      }
      // Same seats as the live hold: nothing to hold again.
      if (mine && sameSeats(seatNos, own)) {
        router.push("/hold");
        return;
      }
      if (pendingBooking) {
        // Exactly the booking's seats: go back to it, no new hold.
        if (own.size > 0 && sameSeats(seatNos, own)) {
          router.push(bookingHref(pendingBooking.id));
          return;
        }
        dismiss();
        setAsk(replaceAskFor(pendingBooking, seatNos));
        return;
      }
      hold(seatNos, clearSelection);
    },
    [known, signedIn, create.isPending, router, tripId, mine, own, pendingBooking, dismiss, hold],
  );

  /** Consent given in the sheet: cancel the booking and hold the picked seats. */
  const confirmReplace = useCallback(
    (clearSelection: () => void) => {
      if (!ask || ask.waitingPayment || create.isPending) return;
      hold(ask.seatNos, clearSelection, ask.bookingId);
    },
    [ask, create.isPending, hold],
  );

  const closeAsk = useCallback(() => {
    setAsk(null);
  }, []);

  // The booking's seats for the sheet's copy, when the cache knows them.
  const cachedBooking = bookingQuery.data?.booking;
  const askBookingSeats =
    ask && cachedBooking?.id === ask.bookingId
      ? cachedBooking.legs.flatMap((l) => l.seats.map((s) => s.seatNo))
      : null;

  return {
    own,
    mine,
    failedSeats,
    errorCode,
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
