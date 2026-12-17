import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { holdKeys, writeCurrentHold } from "@/hooks/use-current-hold";
import { orderKeys, writeCurrentOrder } from "@/hooks/use-current-order";
import { parseApiError } from "@/lib/api-error";
import { bookingKeys } from "@/lib/booking-keys";
import { clockOffsetMs } from "@/lib/countdown";
import { isAwaitingResult, latestPayment } from "@/lib/order-payment";
import type { Booking } from "@/types/booking";
import type { Order, OrderSnapshot } from "@/types/order";
import type { CardPaymentBody, CreatePaymentBody } from "../utils/payment-form";
import { shouldPollForLateResult } from "../utils/payment-state";
import type { CreateBookingBody } from "../utils/to-booking-request";
import { cancelOrder, createOrder, createPayment, fetchOrder } from "./orders-api";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const AWAITING_POLL_MS = 1000;
/** How long after a pending order's deadline the refetch runs (clock skew, request time). */
const DEADLINE_REFETCH_MARGIN_MS = 500;

export interface OrderPollOptions {
  /** Poll while the latest attempt awaits its result. */
  awaiting?: boolean;
  /** Also poll while a late callback may still turn an expired order into a refund. */
  lateResult?: boolean;
  /**
   * Refetch a pending order just after its deadline, so the page reads it
   * expired then (the API judges by `expires_at`, not by the sweeper).
   */
  deadline?: boolean;
}

/**
 * The poll interval for a fetched order. Server-now is the response's
 * `serverTime` plus the time since it arrived (`receivedAt`, device clock).
 */
export function orderRefetchInterval(
  data: Order | undefined,
  opts: OrderPollOptions,
  receivedAt: number,
  nowMs: number,
): number | false {
  if (!data) return false;
  if (opts.awaiting && isAwaitingResult(data)) return AWAITING_POLL_MS;
  const serverNow = nowMs + clockOffsetMs(data.serverTime, receivedAt);
  if (opts.lateResult && shouldPollForLateResult(data, serverNow)) return AWAITING_POLL_MS;
  if (opts.deadline && data.status === "pending_payment") {
    const untilDeadline = Date.parse(data.expiresAt) - serverNow;
    // Past it by this clock but still pending: poll until the API agrees.
    return untilDeadline > 0 ? untilDeadline + DEADLINE_REFETCH_MARGIN_MS : AWAITING_POLL_MS;
  }
  return false;
}

export type CurrentOrderSync = "clear" | "refetch" | null;

/**
 * What a fetched order means for the cached current order (the
 * HoldResumeBanner's): nothing unless the cache holds this order. Once it is
 * no longer pending it cannot be current ("clear"); while it stays pending a
 * latest attempt that differs from the cached one makes the cache stale
 * ("refetch", either side may be the newer one).
 */
export function currentOrderSync(
  current: OrderSnapshot | undefined,
  fetched: Order,
): CurrentOrderSync {
  const cached = current?.order;
  if (cached?.id !== fetched.id) return null;
  if (fetched.status !== "pending_payment") return "clear";
  const before = latestPayment(cached);
  const after = latestPayment(fetched);
  return before?.id !== after?.id || before?.status !== after?.status ? "refetch" : null;
}

/**
 * `currentOrderSync` read from one booking of the order: the booking carries
 * only the latest attempt's status, so a differing status is what makes the
 * cache stale.
 */
export function currentOrderSyncFromBooking(
  current: OrderSnapshot | undefined,
  fetched: Booking,
): CurrentOrderSync {
  const cached = current?.order;
  if (cached?.id !== fetched.orderId) return null;
  if (fetched.status !== "pending_payment") return "clear";
  return (latestPayment(cached)?.status ?? null) !== fetched.latestPaymentStatus ? "refetch" : null;
}

/**
 * Applies a sync decision: "clear" writes no current order at once (so the
 * banner does not show a paid or expired order) and both refetch the current
 * order, which may be another one by now.
 */
async function applyCurrentOrderSync(
  queryClient: QueryClient,
  action: CurrentOrderSync,
  receivedAt: number,
): Promise<void> {
  if (action === null) return;
  if (action === "clear") await writeCurrentOrder(queryClient, { order: null, receivedAt });
  await queryClient.invalidateQueries({ queryKey: orderKeys.current() });
}

/** Brings the cached current order up to date with a fetched order (`currentOrderSync`). */
export async function syncCurrentOrder(
  queryClient: QueryClient,
  fetched: Order,
  receivedAt = Date.now(),
): Promise<void> {
  const current = queryClient.getQueryData<OrderSnapshot>(orderKeys.current());
  await applyCurrentOrderSync(queryClient, currentOrderSync(current, fetched), receivedAt);
}

/** Brings the cached current order up to date with a fetched booking of it. */
export async function syncCurrentOrderFromBooking(
  queryClient: QueryClient,
  fetched: Booking,
  receivedAt = Date.now(),
): Promise<void> {
  const current = queryClient.getQueryData<OrderSnapshot>(orderKeys.current());
  await applyCurrentOrderSync(
    queryClient,
    currentOrderSyncFromBooking(current, fetched),
    receivedAt,
  );
}

/**
 * Every booking is refetched when a fetched order is no longer pending while
 * the cached copy still was: its bookings were confirmed, expired or
 * cancelled with it, so My Bookings and the booking pages are out of date.
 * Call it after the fetch and before the new order is stored.
 */
export async function syncOrderBookings(queryClient: QueryClient, fetched: Order): Promise<void> {
  const cached = queryClient.getQueryData<Order>(orderKeys.detail(fetched.id));
  if (cached?.status !== "pending_payment" || fetched.status === "pending_payment") return;
  await queryClient.invalidateQueries({ queryKey: bookingKeys.all });
}

/**
 * One order. `pollWhileAwaiting` / `pollWhileLateResult` / `refetchAtDeadline`:
 * refetch per `orderRefetchInterval`. Every fetch also brings the cached current order
 * (`syncCurrentOrder`) and, once the order leaves `pending_payment`, every
 * booking (`syncOrderBookings`) up to date.
 */
export function useOrder(
  id: string,
  opts?: {
    pollWhileAwaiting?: boolean;
    pollWhileLateResult?: boolean;
    refetchAtDeadline?: boolean;
  },
) {
  const queryClient = useQueryClient();
  const poll: OrderPollOptions = {
    awaiting: opts?.pollWhileAwaiting === true,
    lateResult: opts?.pollWhileLateResult === true,
    deadline: opts?.refetchAtDeadline === true,
  };
  const polling = Object.values(poll).includes(true);
  return useQuery({
    queryKey: orderKeys.detail(id),
    queryFn: async () => {
      const order = await fetchOrder(id);
      // The cache still holds the previous copy until this returns.
      void syncOrderBookings(queryClient, order);
      void syncCurrentOrder(queryClient, order);
      return order;
    },
    // A 4xx (not found, someone else's) will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
    refetchInterval: polling
      ? (query) =>
          orderRefetchInterval(query.state.data, poll, query.state.dataUpdatedAt, Date.now())
      : false,
  });
}

/**
 * The cache after POST /orders answered. A pending order is the current one
 * and its hold is gone. The idempotent 200 for an already converted hold can
 * return an order that has since been cancelled or expired: that is not
 * current, so both keys are refetched instead of guessed.
 */
export async function applyCreatedOrder(
  queryClient: QueryClient,
  order: Order,
  receivedAt = Date.now(),
): Promise<void> {
  queryClient.setQueryData(orderKeys.detail(order.id), order);
  if (order.status === "pending_payment") {
    await writeCurrentOrder(queryClient, { order, receivedAt });
    await writeCurrentHold(queryClient, { hold: null, receivedAt });
    return;
  }
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: orderKeys.current() }),
    queryClient.invalidateQueries({ queryKey: holdKeys.current() }),
  ]);
}

/** Turns the hold into an order (see `applyCreatedOrder` for the cache). */
export function useCreateOrder() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateBookingBody) => createOrder(body),
    onSuccess: ({ order }) => applyCreatedOrder(queryClient, order),
  });
}

/**
 * The cache after a payment attempt started: the order (its new `payments`),
 * the current order and every booking (My Bookings and the booking pages
 * show the order's latest attempt) are refetched.
 */
export async function applyOrderPayment(queryClient: QueryClient, orderId: string): Promise<void> {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: orderKeys.detail(orderId) }),
    queryClient.invalidateQueries({ queryKey: orderKeys.current() }),
    queryClient.invalidateQueries({ queryKey: bookingKeys.all }),
  ]);
}

/** One payment attempt for the whole order (see `applyOrderPayment` for the cache). */
export function useCreatePayment(orderId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      body,
      idempotencyKey,
    }: {
      body: CreatePaymentBody | CardPaymentBody;
      idempotencyKey: string;
    }) => createPayment(orderId, body, idempotencyKey),
    onSuccess: () => applyOrderPayment(queryClient, orderId),
  });
}

/**
 * The cache after an order was cancelled: the order itself, and the current
 * order (a cancelled one is no longer current) and every booking (each one of
 * the order is now cancelled) refetched.
 */
export async function applyOrderCancel(queryClient: QueryClient, order: Order): Promise<void> {
  queryClient.setQueryData(orderKeys.detail(order.id), order);
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: orderKeys.current() }),
    queryClient.invalidateQueries({ queryKey: bookingKeys.all }),
  ]);
}

/** Cancels an unpaid order with every booking of it. */
export function useCancelOrder(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => cancelOrder(id),
    onSuccess: (order) => applyOrderCancel(queryClient, order),
  });
}
