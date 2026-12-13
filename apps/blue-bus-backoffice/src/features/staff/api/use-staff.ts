import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  queryOptions,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import type {
  CreateStaffInput,
  StaffMember,
  StaffPreset,
  StaffStatus,
  StaffTripScope,
  UpdateStaffInput,
} from "../types";
import {
  activateStaff,
  addHomeStation,
  assignTrip,
  createStaff,
  deactivateStaff,
  fetchStaff,
  listStaff,
  listStaffTrips,
  listStations,
  listTripsForDay,
  removeHomeStation,
  setStaffPassword,
  unassignTrip,
  updateStaff,
} from "./staff-api";

export const staffKeys = {
  all: ["staff"] as const,
  lists: () => [...staffKeys.all, "list"] as const,
  list: (status: StaffStatus) => [...staffKeys.lists(), status] as const,
  member: (id: string) => [...staffKeys.all, "member", id] as const,
  trips: (id: string, scope: StaffTripScope) => [...staffKeys.all, "trips", id, scope] as const,
  picker: (date: string, staffId: string) => [...staffKeys.all, "picker", date, staffId] as const,
  stations: () => [...staffKeys.all, "stations"] as const,
};

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

// A 4xx will not change on a retry.
const retryPolicy = (failures: number, error: unknown) => failures < 1 && retryable(error);

export function useStaffList(status: StaffStatus) {
  return useInfiniteQuery({
    queryKey: staffKeys.list(status),
    queryFn: ({ pageParam }) => listStaff(status, pageParam),
    initialPageParam: 1,
    getNextPageParam: (last) => last.nextPage ?? undefined,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

export function useStaffMember(id: string) {
  return useQuery({
    queryKey: staffKeys.member(id),
    queryFn: () => fetchStaff(id),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

export function useStaffTrips(staffId: string, scope: StaffTripScope) {
  return useInfiniteQuery({
    queryKey: staffKeys.trips(staffId, scope),
    queryFn: ({ pageParam }) => listStaffTrips(staffId, scope, pageParam),
    initialPageParam: 1,
    getNextPageParam: (last) => last.nextPage ?? undefined,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/** The picker's day. `enabled` lets the dialog fetch only while open. */
export function useTripsForDay(date: string, staffId: string, enabled = true) {
  return useQuery({
    queryKey: staffKeys.picker(date, staffId),
    queryFn: () => listTripsForDay(date, staffId),
    enabled,
    retry: retryPolicy,
    staleTime: 0,
  });
}

/**
 * Active stations for the home-station picker. Refetched on every mount: a
 * station created or deactivated on the catalogue pages must show up at once.
 */
export function stationsQueryOptions(enabled: boolean) {
  return queryOptions({
    queryKey: staffKeys.stations(),
    queryFn: listStations,
    enabled,
    retry: retryPolicy,
    staleTime: 5 * 60_000,
    refetchOnMount: "always",
  });
}

export function useStations(enabled = true) {
  return useQuery(stationsQueryOptions(enabled));
}

function invalidateStaff(queryClient: QueryClient, id: string): Promise<unknown> {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: staffKeys.member(id) }),
    queryClient.invalidateQueries({ queryKey: staffKeys.lists() }),
    queryClient.invalidateQueries({ queryKey: [...staffKeys.all, "trips", id] }),
    queryClient.invalidateQueries({
      queryKey: staffKeys.all,
      predicate: (q) => q.queryKey[1] === "picker" && q.queryKey[3] === id,
    }),
  ]);
}

/**
 * Only the returned member goes into the query cache. A mutation's variables do
 * land in the MutationCache, so the two calls that carry a password set
 * `gcTime: 0`: the mutation is dropped as soon as its observer unmounts.
 */
function putMember(queryClient: QueryClient, member: StaffMember): void {
  queryClient.setQueryData(staffKeys.member(member.id), member);
}

export function useUpdatePreset(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (preset: StaffPreset) => updateStaff(staffId, { preset }),
    retry: retryPolicy,
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function createStaffMutationOptions(queryClient: QueryClient) {
  return {
    mutationFn: (input: CreateStaffInput) => createStaff(input),
    gcTime: 0,
    onSuccess: (member: StaffMember) => {
      putMember(queryClient, member);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: staffKeys.lists() }),
  };
}

export function useCreateStaff() {
  const queryClient = useQueryClient();
  return useMutation(createStaffMutationOptions(queryClient));
}

export function useUpdateStaff(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: UpdateStaffInput) => updateStaff(staffId, input),
    retry: retryPolicy,
    onSuccess: (member) => {
      putMember(queryClient, member);
    },
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function useDeactivateStaff(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => deactivateStaff(staffId),
    onSuccess: (member) => {
      putMember(queryClient, member);
    },
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function useActivateStaff(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => activateStaff(staffId),
    onSuccess: (member) => {
      putMember(queryClient, member);
    },
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function setPasswordMutationOptions(queryClient: QueryClient, staffId: string) {
  return {
    mutationFn: (password: string) => setStaffPassword(staffId, password),
    gcTime: 0,
    onSuccess: (member: StaffMember) => {
      putMember(queryClient, member);
    },
    onSettled: () => invalidateStaff(queryClient, staffId),
  };
}

export function useSetStaffPassword(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation(setPasswordMutationOptions(queryClient, staffId));
}

export function useAddHomeStation(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (stationId: string) => addHomeStation(staffId, stationId),
    retry: retryPolicy,
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function useRemoveHomeStation(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (stationId: string) => removeHomeStation(staffId, stationId),
    retry: retryPolicy,
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function useAssignTrip(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (tripId: string) => assignTrip(staffId, tripId),
    retry: retryPolicy,
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}

export function useUnassignTrip(staffId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (tripId: string) => unassignTrip(staffId, tripId),
    retry: retryPolicy,
    onSettled: () => invalidateStaff(queryClient, staffId),
  });
}
