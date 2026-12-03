import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { bookingKeys, writeCurrentBooking } from "@/hooks/use-current-booking";
import { holdKeys, writeCurrentHold } from "@/hooks/use-current-hold";
import { parseApiError } from "@/lib/api-error";
import type { Booking } from "@/types/booking";
import { createBooking, fetchBooking } from "./bookings-api";
import type { CreateBookingBody } from "../utils/to-booking-request";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

export function useBooking(id: string) {
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: () => fetchBooking(id),
    // A 4xx (not found, someone else's) will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/**
 * The cache after POST /bookings answered. A pending booking is the current
 * one and its hold is gone. The idempotent 200 for an already converted hold
 * can return a booking that has since been cancelled or expired: that is not
 * current, so both keys are refetched instead of guessed.
 */
export async function applyCreatedBooking(
  queryClient: QueryClient,
  booking: Booking,
  receivedAt = Date.now(),
): Promise<void> {
  queryClient.setQueryData(bookingKeys.detail(booking.id), booking);
  if (booking.status === "pending_payment") {
    await writeCurrentBooking(queryClient, { booking, receivedAt });
    await writeCurrentHold(queryClient, { hold: null, receivedAt });
    return;
  }
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: bookingKeys.current() }),
    queryClient.invalidateQueries({ queryKey: holdKeys.current() }),
  ]);
}

/** Turns the hold into a booking (see `applyCreatedBooking` for the cache). */
export function useCreateBooking() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateBookingBody) => createBooking(body),
    onSuccess: ({ booking }) => applyCreatedBooking(queryClient, booking),
  });
}
