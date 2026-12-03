import { useQuery } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { TripQuery } from "../utils/search-params";
import { searchTrips } from "./trips-api";

export const tripKeys = {
  all: ["trips"] as const,
  search: (q: TripQuery) => [...tripKeys.all, "search", q.from, q.to, q.date] as const,
};

/** Disabled while `q` is null (the url does not carry a complete search yet). */
export function useTripSearch(q: TripQuery | null) {
  return useQuery({
    queryKey: q ? tripKeys.search(q) : [...tripKeys.all, "idle"],
    queryFn: () => (q ? searchTrips(q) : Promise.resolve([])),
    enabled: q !== null,
    staleTime: 15_000,
    // A 4xx means the query itself is wrong; asking again will not help.
    retry: (failures, error) => {
      const { status } = parseApiError(error);
      return (status === 0 || status >= 500) && failures < 1;
    },
  });
}
