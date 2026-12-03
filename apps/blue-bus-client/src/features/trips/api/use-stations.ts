import { useQuery } from "@tanstack/react-query";
import { fetchStations } from "./stations-api";

export const stationKeys = {
  all: ["stations"] as const,
};

export function useStations() {
  return useQuery({
    queryKey: stationKeys.all,
    queryFn: fetchStations,
    staleTime: 5 * 60_000,
  });
}
