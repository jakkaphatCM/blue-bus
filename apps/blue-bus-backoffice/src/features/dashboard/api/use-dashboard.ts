import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type { DateRange } from "../types";
import { fetchBookingSummary, fetchDashboard } from "./dashboard-api";
import { dashboardKeys } from "./keys";

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

const retry = (failures: number, error: unknown) => failures < 1 && retryable(error);

const REFRESH_MS = 60_000;

export function useBookingSummary(range: DateRange) {
  return useQuery({
    queryKey: dashboardKeys.summary(range),
    queryFn: () => fetchBookingSummary(range),
    placeholderData: keepPreviousData,
    refetchInterval: REFRESH_MS,
    refetchOnWindowFocus: true,
    retry,
    staleTime: 0,
  });
}

export function useDashboard() {
  return useQuery({
    queryKey: dashboardKeys.figures(),
    queryFn: fetchDashboard,
    refetchInterval: REFRESH_MS,
    refetchOnWindowFocus: true,
    retry,
    staleTime: 0,
  });
}
