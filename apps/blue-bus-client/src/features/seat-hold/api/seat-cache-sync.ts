import type { QueryClient } from "@tanstack/react-query";
import type { SeatEvent, SeatMap } from "../types";
import { applySeatEvent } from "../utils/seat-events";
import { openPendingSeatEvents } from "./pending-seat-events";
import { seatMapKeys } from "./use-seat-map";

export interface SeatCacheSync {
  /** `ready` / `resync`: make sure a snapshot fetch starts after this call. */
  reloadSnapshot: () => Promise<void>;
  /** `seat`: patch the cached map, or buffer the event until the first map lands. */
  applyEvent: (e: SeatEvent) => void;
  dispose: () => void;
}

/** Binds one seat stream to the trip's seat-map cache entry. */
export function createSeatCacheSync(queryClient: QueryClient, tripId: string): SeatCacheSync {
  const queryKey = seatMapKeys.detail(tripId);
  const pending = openPendingSeatEvents(queryClient, tripId);

  return {
    reloadSnapshot: async () => {
      // With data, invalidate cancels the running fetch and starts another.
      // Without data, TanStack would hand back the running first fetch, which
      // may have read the seats before the server started listening; cancel it
      // (reverting to pending, so no error shows) and fetch again.
      if (queryClient.getQueryData(queryKey) === undefined) {
        await queryClient.cancelQueries({ queryKey, exact: true });
      }
      await queryClient.invalidateQueries({ queryKey, exact: true });
    },
    applyEvent: (e) => {
      const current = queryClient.getQueryData<SeatMap>(queryKey);
      if (!current) {
        pending.add(e);
        return;
      }
      // The first map has landed with the buffer applied; later events go
      // straight to the cache.
      pending.clear();
      const next = applySeatEvent(current, e);
      if (next !== current) queryClient.setQueryData(queryKey, next);
    },
    dispose: () => {
      pending.close();
    },
  };
}
