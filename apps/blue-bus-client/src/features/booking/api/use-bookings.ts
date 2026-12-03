import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { bookingKeys, writeCurrentBooking } from "@/hooks/use-current-booking";
import { writeCurrentHold } from "@/hooks/use-current-hold";
import { createBooking, fetchBooking } from "./bookings-api";
import type { CreateBookingBody } from "../utils/to-booking-request";

export function useBooking(id: string) {
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: () => fetchBooking(id),
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/** Turns the hold into a booking: it becomes the current booking and the hold is gone. */
export function useCreateBooking() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateBookingBody) => createBooking(body),
    onSuccess: async ({ booking }) => {
      const receivedAt = Date.now();
      queryClient.setQueryData(bookingKeys.detail(booking.id), booking);
      await writeCurrentBooking(queryClient, { booking, receivedAt });
      await writeCurrentHold(queryClient, { hold: null, receivedAt });
    },
  });
}
