import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { retryPolicy, tripsKeys } from "@/features/trips";
import { parseApiError } from "@/lib/api-error";
import type { CheckInMethod } from "../types";
import { checkIn, getManifest, listCheckIns, lookupBooking, verifyTicket } from "./check-in-api";
import { checkInKeys } from "./keys";

/** Counts move as other staff check passengers in; react-query pauses this while the tab is hidden. */
export const MANIFEST_REFETCH_MS = 10_000;

/** Polls while `poll`, but never a trip the API answered 404 for (gone or no longer covered). */
export function manifestRefetchInterval(poll: boolean, error: unknown): number | false {
  if (error && parseApiError(error).status === 404) return false;
  return poll ? MANIFEST_REFETCH_MS : false;
}

export function useManifest(tripId: string, { poll }: { poll: boolean }) {
  return useQuery({
    queryKey: checkInKeys.manifest(tripId),
    queryFn: () => getManifest(tripId),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnWindowFocus: true,
    refetchInterval: (q) => manifestRefetchInterval(poll, q.state.error),
  });
}

export function useCheckInHistory(tripId: string) {
  return useQuery({
    queryKey: checkInKeys.history(tripId),
    queryFn: () => listCheckIns(tripId),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnWindowFocus: true,
    // Mounted only while its tab is open, so polling here is polling while visible.
    refetchInterval: (q) => manifestRefetchInterval(true, q.state.error),
  });
}

export function useLookup(tripId: string) {
  return useMutation({ mutationFn: (reference: string) => lookupBooking(tripId, reference) });
}

/** Judges one scanned QR token on the server; nothing changes. */
export function useVerify(tripId: string) {
  return useMutation({ mutationFn: (token: string) => verifyTicket(tripId, token) });
}

/** Checks tickets in; the manifest, history and Staff home counts refetch either way. */
export function useCheckIn(tripId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ ticketIds, method }: { ticketIds: string[]; method: CheckInMethod }) =>
      checkIn(tripId, ticketIds, method),
    onSettled: () => queryClient.invalidateQueries({ queryKey: tripsKeys.all }),
  });
}
