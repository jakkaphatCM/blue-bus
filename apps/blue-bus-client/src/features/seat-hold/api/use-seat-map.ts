import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { SeatMap } from "../types";
import { mergeSnapshot } from "../utils/seat-events";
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
 * A trip's seat map. Always fetched fresh when the map opens (SEAT-03): no
 * stale time, a refetch on every mount, and no cache kept once the page is
 * left. Live events are written into the same cache entry by
 * `useSeatStream`; each snapshot is merged into it so a seat whose live
 * version is newer survives a slower fetch (Review Focus 1).
 */
export function useSeatMap(tripId: string, { pollMs }: UseSeatMapOptions = {}) {
  const queryClient = useQueryClient();
  const key = seatMapKeys.detail(tripId);
  return useQuery({
    queryKey: key,
    queryFn: async () => {
      const next = await fetchSeatMap(tripId);
      // Read the cache after the fetch: events that landed while it was in
      // flight must take part in the merge.
      return mergeSnapshot(queryClient.getQueryData<SeatMap>(key), next);
    },
    staleTime: 0,
    gcTime: 0,
    refetchOnMount: "always",
    refetchInterval: pollMs ?? false,
    // A 4xx (unknown trip) will not change on a retry.
    retry: (failures, error) => {
      const { status } = parseApiError(error);
      return (status === 0 || status >= 500) && failures < 1;
    },
  });
}
