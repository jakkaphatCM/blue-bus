import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { bookingKeys, writeCurrentBooking } from "@/hooks/use-current-booking";
import { holdKeys, writeCurrentHold } from "@/hooks/use-current-hold";
import { parseApiError } from "@/lib/api-error";
import { isAwaitingResult } from "@/lib/booking-payment";
import type { Booking } from "@/types/booking";
import type { CreatePaymentBody } from "../utils/payment-form";
import type { CreateBookingBody } from "../utils/to-booking-request";
import { createBooking, fetchBooking } from "./bookings-api";
import { createPayment } from "./payments-api";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const AWAITING_POLL_MS = 1000;

/** Every second while the latest payment attempt is pending; otherwise no polling. */
export function awaitingRefetchInterval(
  data: Booking | undefined,
): typeof AWAITING_POLL_MS | false {
  return isAwaitingResult(data) ? AWAITING_POLL_MS : false;
}

/** `pollWhileAwaiting`: refetch per `awaitingRefetchInterval`. */
export function useBooking(id: string, opts?: { pollWhileAwaiting?: boolean }) {
  const poll = opts?.pollWhileAwaiting === true;
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: () => fetchBooking(id),
    // A 4xx (not found, someone else's) will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
    refetchInterval: poll ? (query) => awaitingRefetchInterval(query.state.data) : false,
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

/** One payment attempt; the booking is refetched for its new `payments`. */
export function useCreatePayment(bookingId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ body, idempotencyKey }: { body: CreatePaymentBody; idempotencyKey: string }) =>
      createPayment(bookingId, body, idempotencyKey),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: bookingKeys.detail(bookingId) }),
  });
}
