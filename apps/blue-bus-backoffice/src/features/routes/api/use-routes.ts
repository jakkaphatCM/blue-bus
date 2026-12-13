import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { routeKeys, settleDeletedDetail, stationKeys } from "@/lib/catalogue-keys";
import type {
  CatalogueQuery,
  CreateRouteInput,
  RouteDetail,
  UpdateRouteStationsInput,
} from "../types";
import {
  createRoute,
  deleteRoute,
  fetchRoute,
  listRoutes,
  listRouteStations,
  setRouteActive,
  updateRouteStations,
} from "./routes-api";

export { routeKeys };

// A 4xx will not change on a retry.
const retryPolicy = (failures: number, error: unknown): boolean => {
  const { status } = parseApiError(error);
  return failures < 1 && (status === 0 || status >= 500);
};

/** A new search or tab keeps the previous rows on screen until its own arrive. */
export function routeListQueryOptions(query?: CatalogueQuery) {
  return {
    queryKey: routeKeys.list(query),
    queryFn: () => listRoutes(query),
    placeholderData: keepPreviousData,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always" as const,
  };
}

/** Without a query: every route of both statuses (the form's duplicate check). */
export function useRouteList(query?: CatalogueQuery) {
  return useQuery(routeListQueryOptions(query));
}

/** The active stations for the pickers; shares the station list's active-tab cache entry. */
export function useRouteStations(enabled = true) {
  return useQuery({
    queryKey: stationKeys.list({ q: "", status: "active" }),
    queryFn: listRouteStations,
    select: (list) => list.items,
    enabled,
    retry: retryPolicy,
    staleTime: 0,
  });
}

export function useRoute(id: string) {
  return useQuery({
    queryKey: routeKeys.detail(id),
    queryFn: () => fetchRoute(id),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

function putRoute(queryClient: QueryClient, route: RouteDetail): void {
  queryClient.setQueryData(routeKeys.detail(route.id), route);
}

/** Every route write changes a station's route counts and verdicts. */
function invalidateRoute(queryClient: QueryClient, id: string): Promise<unknown> {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: routeKeys.lists() }),
    queryClient.invalidateQueries({ queryKey: routeKeys.detail(id) }),
    queryClient.invalidateQueries({ queryKey: stationKeys.all }),
  ]);
}

/** Not retried: a retry after a lost response would answer ROUTE_EXISTS. */
export function createRouteMutationOptions(queryClient: QueryClient) {
  return {
    mutationFn: (input: CreateRouteInput) => createRoute(input),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: routeKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: routeKeys.details() }),
        queryClient.invalidateQueries({ queryKey: stationKeys.all }),
      ]),
  };
}

export function useCreateRoute() {
  const queryClient = useQueryClient();
  return useMutation(createRouteMutationOptions(queryClient));
}

export function updateRouteStationsMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (input: UpdateRouteStationsInput) => updateRouteStations(id, input),
    retry: retryPolicy,
    onSuccess: (route: RouteDetail) => {
      putRoute(queryClient, route);
    },
    // The reverse link of this route and of the old and new reverse can change.
    onSettled: () =>
      Promise.all([
        invalidateRoute(queryClient, id),
        queryClient.invalidateQueries({ queryKey: routeKeys.details() }),
      ]),
  };
}

export function useUpdateRouteStations(id: string) {
  const queryClient = useQueryClient();
  return useMutation(updateRouteStationsMutationOptions(queryClient, id));
}

/** Activate or deactivate; either is a no-op on a route already in that status, so it may retry. */
export function setRouteActiveMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (active: boolean) => setRouteActive(id, active),
    retry: retryPolicy,
    onSuccess: (route: RouteDetail) => {
      putRoute(queryClient, route);
    },
    // The reverse's detail shows this route's status.
    onSettled: () =>
      Promise.all([
        invalidateRoute(queryClient, id),
        queryClient.invalidateQueries({ queryKey: routeKeys.details() }),
      ]),
  };
}

export function useSetRouteActive(id: string) {
  const queryClient = useQueryClient();
  return useMutation(setRouteActiveMutationOptions(queryClient, id));
}

/**
 * A deleted route's detail is never refetched (`settleDeletedDetail`); the
 * other route details (its reverse lists it) are, on success and on a refusal.
 */
export function deleteRouteMutationOptions(queryClient: QueryClient, id: string) {
  const deleted = routeKeys.detail(id);
  return {
    mutationFn: () => deleteRoute(id),
    onSuccess: () => settleDeletedDetail(queryClient, deleted),
    onSettled: (_data: unknown, error: unknown) =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: routeKeys.lists() }),
        error
          ? queryClient.invalidateQueries({ queryKey: routeKeys.details() })
          : queryClient.invalidateQueries({
              queryKey: routeKeys.details(),
              predicate: (query) => query.queryKey[2] !== id,
            }),
        queryClient.invalidateQueries({ queryKey: stationKeys.all }),
      ]),
  };
}

export function useDeleteRoute(id: string) {
  const queryClient = useQueryClient();
  return useMutation(deleteRouteMutationOptions(queryClient, id));
}
