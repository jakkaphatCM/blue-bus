import { useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { SeatMap } from "../types";
import { mergeSnapshot } from "../utils/seat-events";
import { applyPendingSeatEvents } from "./pending-seat-events";
import { fetchSeatMap } from "./seat-map-api";

export const seatMapKeys = {
  all: ["seat-map"] as const,
  detail: (tripId: string) => [...seatMapKeys.all, tripId] as const,
};

export interface UseSeatMapOptions {
  /** Reload the snapshot this often (degraded mode); off when undefined. */
  pollMs?: number;
}

/**
 * Loads a snapshot and folds in what the live stream already knows: first the
 * events buffered while the cache was still empty, then the cached map (a
 * seat whose live version is newer survives a slower fetch, Review Focus 1).
 * Both are read after the fetch, so events that land while it is in flight
 * take part.
 */
export function seatMapQueryFn(queryClient: QueryClient, tripId: string) {
  return async (): Promise<SeatMap> => {
    const fetched = await fetchSeatMap(tripId);
    const next = applyPendingSeatEvents(queryClient, tripId, fetched);
    return mergeSnapshot(queryClient.getQueryData<SeatMap>(seatMapKeys.detail(tripId)), next);
  };
}

/**
 * Query options for a trip's seat map. Always fetched fresh when the map
 * opens (SEAT-03): no stale time, a refetch on every mount, and no cache kept
 * once the page is left. Live events are written into the same cache entry by
 * `useSeatStream`.
 */
export function seatMapQueryOptions(queryClient: QueryClient, tripId: string, pollMs?: number) {
  return {
    queryKey: seatMapKeys.detail(tripId),
    queryFn: seatMapQueryFn(queryClient, tripId),
    staleTime: 0,
    gcTime: 0,
    refetchOnMount: "always" as const,
    refetchInterval: pollMs ?? (false as const),
    // A 4xx (unknown trip) will not change on a retry.
    retry: (failures: number, error: unknown) => {
      const { status } = parseApiError(error);
      return (status === 0 || status >= 500) && failures < 1;
    },
  };
}

export function useSeatMap(tripId: string, { pollMs }: UseSeatMapOptions = {}) {
  const queryClient = useQueryClient();
  return useQuery(seatMapQueryOptions(queryClient, tripId, pollMs));
}
