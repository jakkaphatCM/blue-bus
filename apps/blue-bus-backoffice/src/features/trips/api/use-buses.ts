import { useQuery } from "@tanstack/react-query";
import type { SlotProbe, TripProbe } from "../types";
import { isProbeComplete, listBuses, listBusUsage } from "./trips-api";
import { tripsKeys } from "./keys";
import { retryPolicy } from "./retry";

/**
 * Buses, with availability when a probe is given. A probe that is not yet
 * complete (a half-filled form) does not fetch: the API answers it with 400.
 */
export function useBuses(probe?: SlotProbe | TripProbe) {
  return useQuery({
    queryKey: tripsKeys.buses(probe),
    queryFn: () => listBuses(probe),
    enabled: probe === undefined || isProbeComplete(probe),
    retry: retryPolicy,
    staleTime: 0,
  });
}

export function useBusUsage() {
  return useQuery({
    queryKey: tripsKeys.usage(),
    queryFn: listBusUsage,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}
