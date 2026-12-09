"use client";

import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { bookingKeys } from "@/lib/booking-keys";
import type { Deadline } from "@/lib/countdown";
import { createHold, fetchCurrentHold } from "@/service/reservations";
import type { HoldLegInput, HoldSnapshot } from "@/types/hold";
import { orderKeys, writeCurrentOrder } from "./use-current-order";

export const holdKeys = {
  all: ["holds"] as const,
  current: () => [...holdKeys.all, "current"] as const,
};

function currentHoldQueryFn(queryClient: QueryClient) {
  return async (): Promise<HoldSnapshot> => {
    const hold = await fetchCurrentHold();
    const receivedAt = Date.now();
    // Keep the hold's full length across refetches of the same hold; only
    // the create response knows it (its serverTime is the creation time).
    const prev = queryClient.getQueryData<HoldSnapshot>(holdKeys.current());
    const totalMs = hold && prev?.hold?.id === hold.id ? prev.totalMs : undefined;
    return totalMs === undefined ? { hold, receivedAt } : { hold, receivedAt, totalMs };
  };
}

/**
 * Writes the current hold after a create or release. An in-flight
 * GET /holds/current (refetchOnMount) is cancelled first: landing after this
 * write, it would put back the hold as it was before the mutation.
 */
export async function writeCurrentHold(
  queryClient: QueryClient,
  snapshot: HoldSnapshot,
): Promise<void> {
  await queryClient.cancelQueries({ queryKey: holdKeys.current() });
  queryClient.setQueryData(holdKeys.current(), snapshot);
}

/**
 * After a successful POST /holds: the new hold is current, and there is no
 * live pending order any more (one would have been refused with 409 unless
 * named, and then it was cancelled in the same transaction). The replaced
 * order and every booking (its bookings are now cancelled) are marked stale
 * so their pages and My Bookings show it.
 */
export async function writeCreatedHold(
  queryClient: QueryClient,
  snapshot: HoldSnapshot,
  replacedOrderId?: string,
): Promise<void> {
  await writeCurrentHold(queryClient, snapshot);
  await writeCurrentOrder(queryClient, { order: null, receivedAt: snapshot.receivedAt });
  if (replacedOrderId) {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: orderKeys.detail(replacedOrderId) }),
      queryClient.invalidateQueries({ queryKey: bookingKeys.all }),
    ]);
  }
}

export interface UseCurrentHoldOptions {
  /** Only for a signed-in user: the endpoint needs a session. */
  enabled: boolean;
}

/**
 * The signed-in user's live hold, with the device time it arrived so the
 * countdown can correct for the device clock. Refetched on every mount so a
 * page never starts from a hold that was replaced or released elsewhere.
 */
export function useCurrentHold({ enabled }: UseCurrentHoldOptions) {
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: holdKeys.current(),
    queryFn: currentHoldQueryFn(queryClient),
    enabled,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

export interface CreateHoldVariables {
  legs: HoldLegInput[];
  /** The caller's pending order to cancel for this hold (B6), after consent. */
  replaceOrderId?: string;
}

/** Holds seats on one trip or both legs of a round trip; the new hold becomes the current one. */
export function useCreateHold() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ legs, replaceOrderId }: CreateHoldVariables) => {
      const hold = await createHold(legs, replaceOrderId);
      const snapshot: HoldSnapshot = {
        hold,
        receivedAt: Date.now(),
        totalMs: Date.parse(hold.expiresAt) - Date.parse(hold.serverTime),
      };
      return snapshot;
    },
    onSuccess: (snapshot, { replaceOrderId }) =>
      writeCreatedHold(queryClient, snapshot, replaceOrderId),
  });
}

/** The countdown deadline of a current-hold snapshot, or null when there is no hold. */
export function holdDeadline(snapshot: HoldSnapshot | undefined): Deadline | null {
  return snapshot?.hold
    ? { ...snapshot.hold, receivedAt: snapshot.receivedAt, totalMs: snapshot.totalMs }
    : null;
}
