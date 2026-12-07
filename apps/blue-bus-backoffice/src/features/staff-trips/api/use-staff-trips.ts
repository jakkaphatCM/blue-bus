import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { TripStep } from "@/features/trips";
import { staffTripsKeys } from "./keys";
import { listStaffTrips, setStaffTripStatus } from "./staff-trips-api";

export function useStaffTripsForDay(date: string) {
  return useQuery({
    queryKey: staffTripsKeys.day(date),
    queryFn: () => listStaffTrips(date),
    // A 4xx will not change on a retry.
    retry: (failures, error) => {
      const { status } = parseApiError(error);
      return failures < 1 && (status === 0 || status >= 500);
    },
    staleTime: 0,
  });
}

/** Moves one trip's status; the list refetches either way (a 404 or 409 means it moved on). */
export function useMoveTripStatus(date: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, to }: { id: string; to: TripStep }) => setStaffTripStatus(id, to),
    onSettled: () => queryClient.invalidateQueries({ queryKey: staffTripsKeys.day(date) }),
  });
}
