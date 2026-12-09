import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { bookingKeys } from "@/lib/booking-keys";
import { clockOffsetMs } from "@/lib/countdown";
import { isBookingAwaiting } from "@/lib/order-payment";
import type {
  Booking,
  BookingSummary,
  BookingTab,
  CancellationRequestReason,
} from "@/types/booking";
import { shouldPollBookingForLateResult } from "../utils/payment-state";
import {
  flattenBookingPages,
  isSummaryAwaiting,
  type BookingListItem,
} from "../utils/booking-list";
import {
  fetchBooking,
  listBookings,
  requestCancellation,
  withdrawCancellationRequest,
} from "./bookings-api";
import { syncCurrentOrderFromBooking } from "./use-orders";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const AWAITING_POLL_MS = 1000;

export interface BookingPollOptions {
  /** Poll while the order's latest attempt awaits its result. */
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
  if (opts.awaiting && isBookingAwaiting(data)) return AWAITING_POLL_MS;
  if (opts.lateResult) {
    const serverNow = nowMs + clockOffsetMs(data.serverTime, receivedAt);
    if (shouldPollBookingForLateResult(data, serverNow)) return AWAITING_POLL_MS;
  }
  return false;
}

/**
 * `pollWhileAwaiting` / `pollWhileLateResult`: refetch per
 * `bookingRefetchInterval`. `refetchOnFocus`: refetch when the window regains
 * focus (the app default is off), so a ticket cancelled or checked in while
 * the tab sat in the background stops looking live. Every fetch also brings
 * the cached current order up to date (`syncCurrentOrderFromBooking`).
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
      void syncCurrentOrderFromBooking(queryClient, booking);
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
 * The cache after a cancellation request was sent or withdrawn: the booking
 * itself, and the lists refetched. A paid booking is never the current order's,
 * so the current order is left alone.
 */
export async function applyCancellationResult(
  queryClient: QueryClient,
  id: string,
  booking: Booking,
): Promise<void> {
  queryClient.setQueryData(bookingKeys.detail(id), booking);
  await queryClient.invalidateQueries({ queryKey: [...bookingKeys.all, "list"] });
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
