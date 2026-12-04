import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { bookingKeys, writeCurrentBooking } from "@/hooks/use-current-booking";
import { holdKeys, writeCurrentHold } from "@/hooks/use-current-hold";
import { parseApiError } from "@/lib/api-error";
import { isAwaitingResult } from "@/lib/booking-payment";
import { clockOffsetMs } from "@/lib/countdown";
import type { Booking } from "@/types/booking";
import type { CreatePaymentBody } from "../utils/payment-form";
import type { CreateBookingBody } from "../utils/to-booking-request";
import { shouldPollForLateResult } from "../utils/payment-state";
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

export interface BookingPollOptions {
  /** Poll while the latest attempt is pending. */
  awaiting?: boolean;
  /** Also poll while a late callback may still turn an expired booking into a refund. */
  lateResult?: boolean;
}

/**
 * The poll interval for a fetched booking. Server-now is the response's
 * `serverTime` plus the time since it arrived (`receivedAt`, device clock).
 */
export function bookingRefetchInterval(
  data: Booking | undefined,
  opts: BookingPollOptions,
  receivedAt: number,
  nowMs: number,
): typeof AWAITING_POLL_MS | false {
  if (!data) return false;
  if (opts.awaiting && isAwaitingResult(data)) return AWAITING_POLL_MS;
  if (opts.lateResult) {
    const serverNow = nowMs + clockOffsetMs(data.serverTime, receivedAt);
    if (shouldPollForLateResult(data, serverNow)) return AWAITING_POLL_MS;
  }
  return false;
}

/** `pollWhileAwaiting` / `pollWhileLateResult`: refetch per `bookingRefetchInterval`. */
export function useBooking(
  id: string,
  opts?: { pollWhileAwaiting?: boolean; pollWhileLateResult?: boolean },
) {
  const poll: BookingPollOptions = {
    awaiting: opts?.pollWhileAwaiting === true,
    lateResult: opts?.pollWhileLateResult === true,
  };
  const polling = Object.values(poll).includes(true);
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: () => fetchBooking(id),
    // A 4xx (not found, someone else's) will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
    refetchInterval: polling
      ? (query) =>
          bookingRefetchInterval(query.state.data, poll, query.state.dataUpdatedAt, Date.now())
      : false,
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
