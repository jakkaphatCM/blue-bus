import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CreateTripInput, TripFilters } from "../types";
import { createTrip, listTrips } from "./trips-api";
import { tripsKeys } from "./keys";
import { retryPolicy } from "./retry";

/** One page of a day's trips (page 1 when `page` is left out). */
export function useTripsForDay(filters: TripFilters & { page: number }) {
  return useQuery({
    queryKey: tripsKeys.day(filters),
    queryFn: () => listTrips(filters),
    placeholderData: keepPreviousData,
    enabled: filters.date !== "",
    retry: retryPolicy,
    staleTime: 0,
  });
}

export function useCreateTrip() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateTripInput) => createTrip(input),
    // Refetch on failure too: a 409 means the bus list under the picker was stale.
    onSettled: () => queryClient.invalidateQueries({ queryKey: tripsKeys.all }),
  });
}
