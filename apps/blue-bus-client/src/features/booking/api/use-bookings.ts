import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { bookingKeys, writeCurrentBooking } from "@/hooks/use-current-booking";
import { holdKeys, writeCurrentHold } from "@/hooks/use-current-hold";
import { parseApiError } from "@/lib/api-error";
import { isAwaitingResult, latestPayment } from "@/lib/booking-payment";
import { clockOffsetMs } from "@/lib/countdown";
import type {
  Booking,
  BookingSnapshot,
  BookingSummary,
  BookingTab,
  CancellationRequestReason,
} from "@/types/booking";
import type { CreatePaymentBody } from "../utils/payment-form";
import type { CreateBookingBody } from "../utils/to-booking-request";
import { shouldPollForLateResult } from "../utils/payment-state";
import {
  flattenBookingPages,
  isSummaryAwaiting,
  type BookingListItem,
} from "../utils/booking-list";
import {
  cancelBooking,
  createBooking,
  fetchBooking,
  listBookings,
  requestCancellation,
  withdrawCancellationRequest,
} from "./bookings-api";
import { createPayment } from "./payments-api";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const AWAITING_POLL_MS = 1000;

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

export type CurrentBookingSync = "clear" | "refetch" | null;

/**
 * What a fetched booking means for the cached current booking (the
 * HoldResumeBanner's): nothing unless the cache holds this booking. Once it
 * is no longer pending it cannot be current ("clear"); while it stays pending
 * a latest attempt that differs from the cached one makes the cache stale
 * ("refetch", either side may be the newer one).
 */
export function currentBookingSync(
  current: BookingSnapshot | undefined,
  fetched: Booking,
): CurrentBookingSync {
  const cached = current?.booking;
  if (cached?.id !== fetched.id) return null;
  if (fetched.status !== "pending_payment") return "clear";
  const before = latestPayment(cached);
  const after = latestPayment(fetched);
  return before?.id !== after?.id || before?.status !== after?.status ? "refetch" : null;
}

/**
 * Applies `currentBookingSync`: "clear" writes no current booking at once (so
 * the banner does not show a paid or expired booking) and both refetch the
 * current booking, which may be another one by now.
 */
export async function syncCurrentBooking(
  queryClient: QueryClient,
  fetched: Booking,
  receivedAt = Date.now(),
): Promise<void> {
  const action = currentBookingSync(
    queryClient.getQueryData<BookingSnapshot>(bookingKeys.current()),
    fetched,
  );
  if (action === null) return;
  if (action === "clear") await writeCurrentBooking(queryClient, { booking: null, receivedAt });
  await queryClient.invalidateQueries({ queryKey: bookingKeys.current() });
}

/**
 * `pollWhileAwaiting` / `pollWhileLateResult`: refetch per
 * `bookingRefetchInterval`. `refetchOnFocus`: refetch when the window regains
 * focus (the app default is off), so a ticket cancelled or checked in while
 * the tab sat in the background stops looking live. Every fetch also brings
 * the cached current booking up to date (`syncCurrentBooking`).
 */
export function useBooking(
  id: string,
  opts?: { pollWhileAwaiting?: boolean; pollWhileLateResult?: boolean; refetchOnFocus?: boolean },
) {
  const queryClient = useQueryClient();
  const poll: BookingPollOptions = {
    awaiting: opts?.pollWhileAwaiting === true,
    lateResult: opts?.pollWhileLateResult === true,
  };
  const polling = Object.values(poll).includes(true);
  return useQuery({
    queryKey: bookingKeys.detail(id),
    queryFn: async () => {
      const booking = await fetchBooking(id);
      void syncCurrentBooking(queryClient, booking);
      return booking;
    },
    // A 4xx (not found, someone else's) will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
    // Only when asked: leaves the app-wide default for every other caller.
    ...(opts?.refetchOnFocus === true ? { refetchOnWindowFocus: true } : {}),
    refetchInterval: polling
      ? (query) =>
          bookingRefetchInterval(query.state.data, poll, query.state.dataUpdatedAt, Date.now())
      : false,
  });
}

/** `select` of `useBookingList`: the pages flattened to items paired with their own `receivedAt`. */
function selectBookingList(data: {
  pages: { items: BookingSummary[]; receivedAt: number }[];
}): BookingListItem[] {
  return flattenBookingPages(data.pages);
}

/**
 * The poll interval for the list: like `useBooking`'s, while any listed
 * booking still awaits its payment result, so its "view status" card turns
 * paid or failed by itself.
 */
export function bookingListRefetchInterval(
  data: { pages: { items: BookingSummary[] }[] } | undefined,
): typeof AWAITING_POLL_MS | false {
  if (!data) return false;
  return data.pages.some((p) => p.items.some(isSummaryAwaiting)) ? AWAITING_POLL_MS : false;
}

/**
 * The customer's bookings for one tab, a page at a time ("ดูเพิ่ม"). Always
 * refetched on mount so a booking that moved tab is not stale, and polled
 * while a booking awaits its payment result (`bookingListRefetchInterval`). `data` is a
 * list of `{ summary, receivedAt }`, de-duplicated by booking id, where
 * `receivedAt` is when that booking's own page arrived.
 */
export function useBookingList(tab: BookingTab) {
  return useInfiniteQuery({
    queryKey: bookingKeys.list(tab),
    queryFn: ({ pageParam }) => listBookings(tab, pageParam),
    initialPageParam: 1,
    getNextPageParam: (last) => last.nextPage ?? undefined,
    // A 4xx will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
    refetchInterval: (query) => bookingListRefetchInterval(query.state.data),
    select: selectBookingList,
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

/**
 * The cache after a cancellation mutation answered: the booking itself, and
 * the list and current booking refetched (a cancelled one is no longer current).
 */
export async function applyCancellationResult(
  queryClient: QueryClient,
  id: string,
  booking: Booking,
): Promise<void> {
  queryClient.setQueryData(bookingKeys.detail(id), booking);
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: [...bookingKeys.all, "list"] }),
    queryClient.invalidateQueries({ queryKey: bookingKeys.current() }),
  ]);
}

/** Cancels an unpaid booking. */
export function useCancelBooking(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => cancelBooking(id),
    onSuccess: (booking) => applyCancellationResult(queryClient, id, booking),
  });
}

/** Sends a cancellation request for a paid booking. */
export function useRequestCancellation(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { reason: CancellationRequestReason; note?: string }) =>
      requestCancellation(id, body),
    onSuccess: (booking) => applyCancellationResult(queryClient, id, booking),
  });
}

/** Withdraws the pending cancellation request. */
export function useWithdrawCancellationRequest(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => withdrawCancellationRequest(id),
    onSuccess: (booking) => applyCancellationResult(queryClient, id, booking),
  });
}
