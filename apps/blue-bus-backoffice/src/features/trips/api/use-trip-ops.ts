import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { EditTripInput, TripStep } from "../types";
import {
  cancelTrip,
  deleteTrip,
  editTrip,
  blockSeats,
  getCancelPreview,
  getTrip,
  getTripSeats,
  setBookingOpen,
  setTripStatus,
  unblockSeats,
} from "./trips-api";
import { tripsKeys } from "./keys";
import { finishDelete, type DeleteSteps } from "./forget-deleted-trip";
import { retryPolicy } from "./retry";

export function useTrip(id: string, options: { refetchOnWindowFocus?: boolean } = {}) {
  return useQuery({
    queryKey: tripsKeys.detail(id),
    queryFn: () => getTrip(id),
    enabled: id !== "",
    retry: retryPolicy,
    staleTime: 0,
    ...options,
  });
}

/** Fetched when the cancel dialog opens, never cached across opens. */
export function useCancelPreview(id: string, enabled: boolean) {
  return useQuery({
    queryKey: tripsKeys.cancelPreview(id),
    queryFn: () => getCancelPreview(id),
    enabled: enabled && id !== "",
    retry: retryPolicy,
    staleTime: 0,
    gcTime: 0,
  });
}

/** Every write refetches the trip lists and details, also on failure: a 409 means the rules moved. */
function useTripWrite<TVars, TData>(fn: (vars: TVars) => Promise<TData>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSettled: () => queryClient.invalidateQueries({ queryKey: tripsKeys.all }),
  });
}

export function useSetStatus(id: string) {
  return useTripWrite((to: TripStep) => setTripStatus(id, to));
}

export function useSetBookingOpen(id: string) {
  return useTripWrite((open: boolean) => setBookingOpen(id, open));
}

export function useEditTrip(id: string) {
  return useTripWrite((input: EditTripInput) => editTrip(id, input));
}

export function useCancelTrip(id: string) {
  return useTripWrite(() => cancelTrip(id));
}

/**
 * A deleted trip is gone: refetching its detail would answer 404 under the admin who just
 * deleted it. Success forgets the trip's own queries, a failure (409) refetches everything.
 */
export function useDeleteTrip(id: string, steps: DeleteSteps) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => deleteTrip(id),
    onSuccess: () => finishDelete(queryClient, id, steps),
    onError: () => queryClient.invalidateQueries({ queryKey: tripsKeys.all }),
  });
}

/** The seat map is a snapshot: refetched on mount, after every write and on window focus. */
export function useTripSeats(id: string) {
  return useQuery({
    queryKey: tripsKeys.seats(id),
    queryFn: () => getTripSeats(id),
    enabled: id !== "",
    retry: retryPolicy,
    staleTime: 0,
    refetchOnWindowFocus: true,
  });
}

export function useBlockSeats(id: string) {
  return useTripWrite((seatNos: string[]) => blockSeats(id, seatNos));
}

export function useUnblockSeats(id: string) {
  return useTripWrite((seatNos: string[]) => unblockSeats(id, seatNos));
}
