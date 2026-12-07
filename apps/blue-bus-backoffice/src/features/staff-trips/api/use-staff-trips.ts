import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { retryPolicy, setTripStatus, type TripStep } from "@/features/trips";
import { staffTripsKeys } from "./keys";
import { listStaffTrips, listUpcomingStaffTrips } from "./staff-trips-api";

export function useStaffTripsForDay(date: string) {
  return useQuery({
    queryKey: staffTripsKeys.day(date),
    queryFn: () => listStaffTrips(date),
    retry: retryPolicy,
    staleTime: 0,
    // A tab left in the background shows stale statuses: refetch when it is back.
    refetchOnWindowFocus: true,
  });
}

export function useUpcomingStaffTrips() {
  return useQuery({
    queryKey: staffTripsKeys.upcoming(),
    queryFn: listUpcomingStaffTrips,
    retry: retryPolicy,
    staleTime: 0,
  });
}

/** Moves one trip's status; the list refetches either way (a 404 or 409 means it moved on). */
export function useMoveTripStatus(date: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, to }: { id: string; to: TripStep }) => setTripStatus(id, to),
    onSettled: () => queryClient.invalidateQueries({ queryKey: staffTripsKeys.day(date) }),
  });
}
