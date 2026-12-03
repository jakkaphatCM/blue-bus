import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { HoldSnapshot } from "../types";
import { createHold, fetchCurrentHold, releaseHold } from "./holds-api";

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

/** Holds seats on one trip; the new hold becomes the current one. */
export function useCreateHold() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ tripId, seatNos }: { tripId: string; seatNos: string[] }) => {
      const hold = await createHold(tripId, seatNos);
      const snapshot: HoldSnapshot = {
        hold,
        receivedAt: Date.now(),
        totalMs: Date.parse(hold.expiresAt) - Date.parse(hold.serverTime),
      };
      return snapshot;
    },
    onSuccess: (snapshot) => writeCurrentHold(queryClient, snapshot),
  });
}

/** Frees a hold; afterwards the user has none. */
export function useReleaseHold() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      try {
        await releaseHold(id);
      } catch (error) {
        // Already gone (expired and swept, or released elsewhere): same outcome.
        if (parseApiError(error).code !== "HOLD_NOT_FOUND") throw error;
      }
    },
    onSuccess: () => writeCurrentHold(queryClient, { hold: null, receivedAt: Date.now() }),
  });
}
