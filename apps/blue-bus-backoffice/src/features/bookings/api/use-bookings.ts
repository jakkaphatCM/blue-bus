import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { BookingFilters } from "../utils/filters";
import { cancelBooking, fetchBooking, fetchBookings, fetchTripsForDay } from "./bookings-api";
import { bookingKeys, CANCELLATION_COUNT_KEY } from "./keys";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const retry = (failures: number, error: unknown) => failures < 1 && retryable(error);

export function useBookings(filters: BookingFilters) {
  return useQuery({
    queryKey: bookingKeys.list(filters),
    queryFn: () => fetchBookings(filters),
    placeholderData: keepPreviousData,
    retry,
    staleTime: 0,
  });
}

export function useBooking(id: string) {
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: () => fetchBooking(id),
    retry,
    staleTime: 0,
  });
}

/** The trips of one day for the trip picker; idle until a date is given. */
export function useTripsForDay(date: string | null) {
  return useQuery({
    queryKey: bookingKeys.day(date ?? ""),
    queryFn: () => fetchTripsForDay(date ?? ""),
    enabled: Boolean(date),
    retry,
    staleTime: 60_000,
  });
}

export function useCancelBooking(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (note: string) => cancelBooking(id, note),
    onSuccess: (booking) => {
      queryClient.setQueryData(bookingKeys.detail(id), booking);
    },
    // Also after a refusal: the booking changed under the Admin, so reload it.
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: bookingKeys.detail(id) }),
        queryClient.invalidateQueries({ queryKey: bookingKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: CANCELLATION_COUNT_KEY }),
      ]),
  });
}
