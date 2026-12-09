"use client";

import { useQuery, type QueryClient } from "@tanstack/react-query";
import type { Deadline } from "@/lib/countdown";
import { fetchCurrentOrder } from "@/service/reservations";
import type { OrderSnapshot } from "@/types/order";

export const orderKeys = {
  all: ["orders"] as const,
  current: () => [...orderKeys.all, "current"] as const,
  detail: (id: string) => [...orderKeys.all, "detail", id] as const,
};

/**
 * Writes the current order after a create. An in-flight GET /orders/current
 * is cancelled first so it cannot land after this write with the state from
 * before it.
 */
export async function writeCurrentOrder(
  queryClient: QueryClient,
  snapshot: OrderSnapshot,
): Promise<void> {
  await queryClient.cancelQueries({ queryKey: orderKeys.current() });
  queryClient.setQueryData(orderKeys.current(), snapshot);
}

export interface UseCurrentOrderOptions {
  /** Only for a signed-in user: the endpoint needs a session. */
  enabled: boolean;
}

/** The signed-in user's pending order; refetched on every mount. */
export function useCurrentOrder({ enabled }: UseCurrentOrderOptions) {
  return useQuery({
    queryKey: orderKeys.current(),
    queryFn: async (): Promise<OrderSnapshot> => {
      const order = await fetchCurrentOrder();
      return { order, receivedAt: Date.now() };
    },
    enabled,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/** The payment deadline of a current-order snapshot, or null when there is none. */
export function orderDeadline(snapshot: OrderSnapshot | undefined): Deadline | null {
  return snapshot?.order
    ? {
        expiresAt: snapshot.order.expiresAt,
        serverTime: snapshot.order.serverTime,
        receivedAt: snapshot.receivedAt,
      }
    : null;
}
