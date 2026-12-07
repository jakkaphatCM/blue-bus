import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { EditTripInput, TripStep } from "../types";
import {
  cancelTrip,
  deleteTrip,
  editTrip,
  getCancelPreview,
  getTrip,
  setBookingOpen,
  setTripStatus,
} from "./trips-api";
import { tripsKeys } from "./keys";
import { retryPolicy } from "./retry";

export function useTrip(id: string) {
  return useQuery({
    queryKey: tripsKeys.detail(id),
    queryFn: () => getTrip(id),
    enabled: id !== "",
    retry: retryPolicy,
    staleTime: 0,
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
 * deleted it. Success refetches everything else; a failure (409) refetches the detail too.
 */
export function useDeleteTrip(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => deleteTrip(id),
    onSettled: (_data, error) =>
      queryClient.invalidateQueries({
        queryKey: tripsKeys.all,
        predicate: (query) => error !== null || !isTripKey(query.queryKey, id),
      }),
  });
}

/** The trip's own queries (detail and cancel preview), which a delete must not refetch. */
function isTripKey(key: readonly unknown[], id: string): boolean {
  return [tripsKeys.detail(id), tripsKeys.cancelPreview(id)].some(
    (own) => key.length === own.length && own.every((part, i) => key[i] === part),
  );
}
