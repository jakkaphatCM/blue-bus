import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { busKeys, settleDeletedDetail } from "@/lib/catalogue-keys";
import type { BusDetail, BusInput, BusListQuery, BusPatch } from "../types";
import {
  attachBusImage,
  createBus,
  deleteBus,
  deleteBusImage,
  getBus,
  listBuses,
  setBusActive,
  updateBus,
} from "./buses-api";

export { busKeys };

// A 4xx will not change on a retry.
const retryPolicy = (failures: number, error: unknown): boolean => {
  const { status } = parseApiError(error);
  return failures < 1 && (status === 0 || status >= 500);
};

/** A new search or tab keeps the previous rows on screen until its own arrive. */
export function busListQueryOptions(query: BusListQuery) {
  return {
    queryKey: busKeys.list(query),
    queryFn: () => listBuses(query),
    placeholderData: keepPreviousData,
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always" as const,
  };
}

export function useBusList(query: BusListQuery) {
  return useQuery(busListQueryOptions(query));
}

export function useBus(id: string) {
  return useQuery({
    queryKey: busKeys.detail(id),
    queryFn: () => getBus(id),
    retry: retryPolicy,
    staleTime: 0,
    refetchOnMount: "always",
  });
}

function putBus(queryClient: QueryClient, bus: BusDetail): void {
  queryClient.setQueryData(busKeys.detail(bus.id), bus);
}

/** Not retried: a retry after a lost response would answer BUS_PLATE_TAKEN. */
export function createBusMutationOptions(queryClient: QueryClient) {
  return {
    mutationFn: (input: BusInput) => createBus(input),
    onSettled: () => queryClient.invalidateQueries({ queryKey: busKeys.all }),
  };
}

export function useCreateBus() {
  const queryClient = useQueryClient();
  return useMutation(createBusMutationOptions(queryClient));
}

export function updateBusMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (patch: BusPatch) => updateBus(id, patch),
    retry: retryPolicy,
    onSuccess: (bus: BusDetail) => {
      putBus(queryClient, bus);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: busKeys.all }),
  };
}

export function useUpdateBus(id: string) {
  const queryClient = useQueryClient();
  return useMutation(updateBusMutationOptions(queryClient, id));
}

/** Activate or deactivate; either is a no-op on a bus already in that status, so it may retry. */
export function setBusActiveMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (active: boolean) => setBusActive(id, active),
    retry: retryPolicy,
    onSuccess: (bus: BusDetail) => {
      putBus(queryClient, bus);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: busKeys.all }),
  };
}

export function useSetBusActive(id: string) {
  const queryClient = useQueryClient();
  return useMutation(setBusActiveMutationOptions(queryClient, id));
}

/** A deleted bus's detail is never refetched (`settleDeletedDetail`); the lists are. */
export function deleteBusMutationOptions(queryClient: QueryClient, id: string) {
  const deleted = busKeys.detail(id);
  return {
    mutationFn: () => deleteBus(id),
    onSuccess: () => settleDeletedDetail(queryClient, deleted),
    onSettled: (_data: unknown, error: unknown) =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: busKeys.lists() }),
        // A refusal (409) means the verdicts were stale: refetch the detail too.
        error ? queryClient.invalidateQueries({ queryKey: busKeys.detail(id) }) : undefined,
      ]),
  };
}

export function useDeleteBus(id: string) {
  const queryClient = useQueryClient();
  return useMutation(deleteBusMutationOptions(queryClient, id));
}

/**
 * After an image write: refresh the lists; a refusal (limit reached, image already gone) means
 * the images on screen are stale, so refetch the detail too.
 */
function settleImageWrite(queryClient: QueryClient, id: string) {
  return (_data: unknown, error: unknown) =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: busKeys.lists() }),
      error ? queryClient.invalidateQueries({ queryKey: busKeys.detail(id) }) : undefined,
    ]);
}

/** Not retried: a retry after a lost response would answer BUS_IMAGE_UPLOAD_NOT_FOUND. */
export function attachBusImageMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (body: { uploadId: string; replaceImageId?: string }) => attachBusImage(id, body),
    onSuccess: (bus: BusDetail) => {
      putBus(queryClient, bus);
    },
    onSettled: settleImageWrite(queryClient, id),
  };
}

export function useAttachBusImage(id: string) {
  const queryClient = useQueryClient();
  return useMutation(attachBusImageMutationOptions(queryClient, id));
}

export function deleteBusImageMutationOptions(queryClient: QueryClient, id: string) {
  return {
    mutationFn: (imageId: string) => deleteBusImage(id, imageId),
    onSuccess: (bus: BusDetail) => {
      putBus(queryClient, bus);
    },
    onSettled: settleImageWrite(queryClient, id),
  };
}

export function useDeleteBusImage(id: string) {
  const queryClient = useQueryClient();
  return useMutation(deleteBusImageMutationOptions(queryClient, id));
}
