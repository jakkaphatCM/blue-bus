"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import { parseApiError } from "@/lib/api-error";
import { holdKeys, useCreateHold, useCurrentHold } from "../api/use-holds";
import { seatMapKeys } from "../api/use-seat-map";
import { unavailableSeatsFrom } from "../utils/hold-errors";
import { signInForSeatsHref } from "../utils/seat-params";
import type { HoldSnapshot, SeatMap } from "../types";
import { clockOffsetMs, remainingMs } from "../utils/countdown";
import { EXPIRED_HOLD_GRACE_MS, ownSeatsFor } from "../utils/own-seats";
import { useHoldCheckpoints } from "./use-countdown";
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

/**
 * Continue on the seat map (H20, H24): a signed-out visitor goes to sign-in
 * and comes back to the same seats; a signed-in user holds the seats and
 * moves on to `/hold`. Also derives the user's own seats on this trip from
 * their current hold, which stay selectable and preselected.
 */
export function useSeatHoldFlow(tripId: string, pax: number, map: SeatMap | undefined) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { known, signedIn } = useSignedIn();
  const current = useCurrentHold({ enabled: signedIn });
  // Once the hold is past its deadline plus the grace, ask the API again so
  // the cache stops carrying a hold that no longer exists.
  const refreshHold = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: holdKeys.current() });
  }, [queryClient]);
  const checkedAt = useHoldCheckpoints(current.data, EXPIRED_HOLD_GRACE_MS, refreshHold);
  const hold = current.data?.hold;
  const offset = hold && current.data ? clockOffsetMs(hold.serverTime, current.data.receivedAt) : 0;
  const live =
    hold && checkedAt !== null ? remainingMs(hold.expiresAt, offset, checkedAt) > 0 : false;
  const leg = hold?.legs.find((l) => l.trip.id === tripId);
  // Own while the hold is live; just after it runs out, only seats the map
  // still shows held (not yet swept). Keyed by content so the Set keeps its
  // identity across renders (the selection hook re-syncs on a new one).
  const ownKey =
    checkedAt === null ? "" : ownSeatsFor(hold, tripId, map, checkedAt, offset).join(",");
  const own = useMemo(() => (ownKey ? new Set(ownKey.split(",")) : NO_SEATS), [ownKey]);
  const mine: MineHold | null =
    leg && live && current.data ? { seatNos: leg.seatNos, snapshot: current.data } : null;

  const create = useCreateHold();
  const [failedSeats, setFailedSeats] = useState<string[]>([]);
  const [errorCode, setErrorCode] = useState<string | null>(null);

  const dismiss = useCallback(() => {
    setFailedSeats([]);
    setErrorCode(null);
  }, []);

  const submit = useCallback(
    (seatNos: string[], clearSelection: () => void) => {
      if (!known || create.isPending) return;
      if (!signedIn) {
        router.push(signInForSeatsHref(tripId, pax, seatNos));
        return;
      }
      // Same seats as the live hold: nothing to hold again.
      if (mine && sameSeats(seatNos, own)) {
        router.push("/hold");
        return;
      }
      dismiss();
      create.mutate(
        { tripId, seatNos },
        {
          onSuccess: () => {
            router.push("/hold");
          },
          onError: (error) => {
            const apiError = parseApiError(error);
            if (apiError.code === "SEATS_UNAVAILABLE") {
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
    [known, signedIn, create, router, tripId, pax, mine, own, dismiss, queryClient],
  );

  return {
    own,
    mine,
    failedSeats,
    errorCode,
    /** Continue is waiting for the session, the hold call or the navigation. */
    busy: !known || create.isPending || create.isSuccess,
    submit,
    dismiss,
  };
}
