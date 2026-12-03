import { useMutation, useQueryClient } from "@tanstack/react-query";
import { writeCurrentHold } from "@/hooks/use-current-hold";
import { parseApiError } from "@/lib/api-error";
import { releaseHold } from "./holds-api";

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
