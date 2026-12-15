"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo } from "react";
import { rememberResultsUrl } from "@/lib/results-memory";
import type { TripSummary } from "@/types/trip";
import {
  activeFilterCount,
  applyFilters,
  clearFilters,
  effectiveFilters,
  readFilters,
  tripFacets,
  writeFilters,
  type FilterLeg,
  type TripFacets,
  type TripFilters,
} from "../utils/trip-filters";
import { queryString } from "../utils/search-params";

export interface UseTripFilters {
  filters: TripFilters;
  effective: TripFilters;
  facets: TripFacets;
  visible: TripSummary[];
  activeCount: number;
  setFilters: (next: TripFilters) => void;
  clear: () => void;
}

/** Filter and sort state of one results leg, kept in the url (replaceState, no navigation). */
export function useTripFilters(leg: FilterLeg, trips: TripSummary[] | undefined): UseTripFilters {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const query = searchParams.toString();

  const filters = useMemo(() => readFilters(new URLSearchParams(query), leg), [query, leg]);
  const facets = useMemo(() => tripFacets(trips ?? []), [trips]);
  const effective = useMemo(() => effectiveFilters(filters, facets), [filters, facets]);
  const visible = useMemo(() => applyFilters(trips ?? [], effective), [trips, effective]);

  useEffect(() => {
    rememberResultsUrl(`${pathname}?${queryString(new URLSearchParams(query))}`);
  }, [pathname, query]);

  const setFilters = useCallback(
    (next: TripFilters) => {
      const params = writeFilters(new URLSearchParams(window.location.search), leg, next);
      window.history.replaceState(null, "", `/trips?${queryString(params)}`);
    },
    [leg],
  );
  const clear = useCallback(() => {
    setFilters(clearFilters(filters));
  }, [setFilters, filters]);

  return {
    filters,
    effective,
    facets,
    visible,
    activeCount: activeFilterCount(effective),
    setFilters,
    clear,
  };
}
