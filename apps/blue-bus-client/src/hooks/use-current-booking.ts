"use client";

import { useQuery, type QueryClient } from "@tanstack/react-query";
import type { Deadline } from "@/lib/countdown";
import { fetchCurrentBooking } from "@/service/reservations";
import type { BookingSnapshot, BookingTab } from "@/types/booking";

export const bookingKeys = {
  all: ["bookings"] as const,
  current: () => [...bookingKeys.all, "current"] as const,
  list: (tab: BookingTab) => [...bookingKeys.all, "list", tab] as const,
  detail: (id: string) => [...bookingKeys.all, "detail", id] as const,
};

/**
 * Writes the current booking after a create. An in-flight GET
 * /bookings/current is cancelled first so it cannot land after this write
 * with the state from before it.
 */
export async function writeCurrentBooking(
  queryClient: QueryClient,
  snapshot: BookingSnapshot,
): Promise<void> {
  await queryClient.cancelQueries({ queryKey: bookingKeys.current() });
  queryClient.setQueryData(bookingKeys.current(), snapshot);
}

export interface UseCurrentBookingOptions {
  /** Only for a signed-in user: the endpoint needs a session. */
  enabled: boolean;
}

/** The signed-in user's pending booking; refetched on every mount. */
export function useCurrentBooking({ enabled }: UseCurrentBookingOptions) {
  return useQuery({
    queryKey: bookingKeys.current(),
    queryFn: async (): Promise<BookingSnapshot> => {
      const booking = await fetchCurrentBooking();
      return { booking, receivedAt: Date.now() };
    },
    enabled,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/** The payment deadline of a current-booking snapshot, or null when there is none. */
export function bookingDeadline(snapshot: BookingSnapshot | undefined): Deadline | null {
  return snapshot?.booking
    ? {
        expiresAt: snapshot.booking.expiresAt,
        serverTime: snapshot.booking.serverTime,
        receivedAt: snapshot.receivedAt,
      }
    : null;
}
