import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { ScheduleInput } from "../types";
import {
  createSchedule,
  deleteSchedule,
  listAdminRoutes,
  listSchedules,
  updateSchedule,
} from "./trips-api";
import { tripsKeys } from "./keys";
import { retryPolicy } from "./retry";

export function useSchedules() {
  return useQuery({
    queryKey: tripsKeys.schedules(),
    queryFn: () => listSchedules(),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/**
 * Routes for the slot form. Refetched on every mount: a route created or
 * deactivated on the catalogue pages must show up at once.
 */
export function adminRoutesQueryOptions() {
  return queryOptions({
    queryKey: tripsKeys.routes(),
    queryFn: listAdminRoutes,
    retry: retryPolicy,
    staleTime: 60_000,
    refetchOnMount: "always",
  });
}

export function useAdminRoutes() {
  return useQuery(adminRoutesQueryOptions());
}

/**
 * A slot write changes slots, bus availability, usage and the day lists. It
 * refetches on failure too: a 404/409 means the data changed under us. The
 * mutation settles after the refetch, so the caller already sees fresh data.
 */
function useInvalidateAll() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: tripsKeys.all });
}

export function useCreateSchedule() {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (input: ScheduleInput) => createSchedule(input),
    onSettled: invalidate,
  });
}

export function useUpdateSchedule(id: string) {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (input: ScheduleInput) => updateSchedule(id, input),
    onSettled: invalidate,
  });
}

export function useDeleteSchedule() {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (id: string) => deleteSchedule(id),
    onSettled: invalidate,
  });
}
