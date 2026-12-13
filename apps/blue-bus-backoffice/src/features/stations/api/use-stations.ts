import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { routeKeys, stationKeys } from "@/lib/catalogue-keys";
import type {
  CatalogueQuery,
  CreateStationInput,
  StationDetail,
  UpdateStationInput,
} from "../types";
import {
  createStation,
  deleteStation,
  fetchStation,
  listStations,
  setStationActive,
  updateStation,
} from "./stations-api";

export { stationKeys };

// A 4xx will not change on a retry.
const retryPolicy = (failures: number, error: unknown): boolean => {
  const { status } = parseApiError(error);
  return failures < 1 && (status === 0 || status >= 500);
};

/** A new search or tab keeps the previous rows on screen until its own arrive. */
export function stationListQueryOptions(query: CatalogueQuery) {
  return {
    queryKey: stationKeys.list(query),
    queryFn: () => listStations(query),
    placeholderData: keepPreviousData,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always" as const,
  };
}

export function useStationList(query: CatalogueQuery) {
  return useQuery(stationListQueryOptions(query));
}

export function useStation(id: string) {
  return useQuery({
    queryKey: stationKeys.detail(id),
    queryFn: () => fetchStation(id),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

function putStation(queryClient: QueryClient, station: StationDetail): void {
  queryClient.setQueryData(stationKeys.detail(station.id), station);
}

/** A name or status change shows on the routes too (labels, usability). */
function invalidateStation(queryClient: QueryClient, id: string): Promise<unknown> {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: stationKeys.lists() }),
    queryClient.invalidateQueries({ queryKey: stationKeys.detail(id) }),
    queryClient.invalidateQueries({ queryKey: routeKeys.all }),
  ]);
}

export function createStationMutationOptions(queryClient: QueryClient) {
  return {
    mutationFn: (input: CreateStationInput) => createStation(input),
    onSuccess: (station: StationDetail) => {
      putStation(queryClient, station);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: stationKeys.lists() }),
  };
}

export function useCreateStation() {
  const queryClient = useQueryClient();
  return useMutation(createStationMutationOptions(queryClient));
}

export function updateStationMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (input: UpdateStationInput) => updateStation(id, input),
    retry: retryPolicy,
    onSuccess: (station: StationDetail) => {
      putStation(queryClient, station);
    },
    onSettled: () => invalidateStation(queryClient, id),
  };
}

export function useUpdateStation(id: string) {
  const queryClient = useQueryClient();
  return useMutation(updateStationMutationOptions(queryClient, id));
}

/** Activate or deactivate; either is a no-op on a station already in that status, so it may retry. */
export function setStationActiveMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (active: boolean) => setStationActive(id, active),
    retry: retryPolicy,
    onSuccess: (station: StationDetail) => {
      putStation(queryClient, station);
    },
    onSettled: () => invalidateStation(queryClient, id),
  };
}

export function useSetStationActive(id: string) {
  const queryClient = useQueryClient();
  return useMutation(setStationActiveMutationOptions(queryClient, id));
}

/** A deleted station's detail is dropped, not refetched (it would answer 404). */
export function deleteStationMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: () => deleteStation(id),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: stationKeys.detail(id) });
    },
    onError: () => queryClient.invalidateQueries({ queryKey: stationKeys.detail(id) }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: stationKeys.lists() }),
  };
}

export function useDeleteStation(id: string) {
  const queryClient = useQueryClient();
  return useMutation(deleteStationMutationOptions(queryClient, id));
}
