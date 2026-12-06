import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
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

export function useAdminRoutes() {
  return useQuery({
    queryKey: tripsKeys.routes(),
    queryFn: listAdminRoutes,
    retry: retryPolicy,
    staleTime: 60_000,
  });
}

/** A slot write changes slots, bus availability, usage and the day lists. */
function useInvalidateAll() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: tripsKeys.all });
}

export function useCreateSchedule() {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (input: ScheduleInput) => createSchedule(input),
    onSuccess: invalidate,
  });
}

export function useUpdateSchedule(id: string) {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (input: ScheduleInput) => updateSchedule(id, input),
    onSuccess: invalidate,
  });
}

export function useDeleteSchedule() {
  const invalidate = useInvalidateAll();
  return useMutation({
    mutationFn: (id: string) => deleteSchedule(id),
    onSuccess: invalidate,
  });
}
