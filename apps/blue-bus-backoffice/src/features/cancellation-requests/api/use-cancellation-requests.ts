import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { useAbility } from "@/lib/casl";
import type { CancellationReview, CancellationTab } from "../types";
import {
  approveCancellationRequest,
  fetchCancellationCount,
  fetchCancellationReview,
  listCancellationRequests,
  rejectCancellationRequest,
} from "./cancellation-requests-api";

export const cancellationKeys = {
  all: ["cancellation-requests"] as const,
  queues: () => [...cancellationKeys.all, "queue"] as const,
  queue: (tab: CancellationTab) => [...cancellationKeys.queues(), tab] as const,
  count: () => [...cancellationKeys.all, "count"] as const,
  review: (id: string) => [...cancellationKeys.all, "review", id] as const,
};

function retryable(error: unknown): boolean {
  const { status } = parseApiError(error);
  return status === 0 || status >= 500;
}

/** The requests of one tab, a page at a time. */
export function useCancellationQueue(tab: CancellationTab) {
  return useInfiniteQuery({
    queryKey: cancellationKeys.queue(tab),
    queryFn: ({ pageParam }) => listCancellationRequests(tab, pageParam),
    initialPageParam: 1,
    getNextPageParam: (last) => last.nextPage ?? undefined,
    // A 4xx will not change on a retry.
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
  });
}

/**
 * Size of the pending tab (nav badge, tab label). Runs only for users who may
 * manage cancellation requests: staff would get a 403.
 */
export function useCancellationCount() {
  const ability = useAbility();
  return useQuery({
    queryKey: cancellationKeys.count(),
    queryFn: fetchCancellationCount,
    enabled: ability.can("manage", "CancellationRequest"),
    staleTime: 30_000,
    refetchOnWindowFocus: true,
    retry: (failures, error) => failures < 1 && retryable(error),
  });
}

/** One request with its booking and customer; always fresh on mount. */
export function useCancellationReview(id: string) {
  return useQuery({
    queryKey: cancellationKeys.review(id),
    queryFn: () => fetchCancellationReview(id),
    retry: (failures, error) => failures < 1 && retryable(error),
    staleTime: 0,
    refetchOnMount: "always",
  });
}

function invalidateAll(queryClient: QueryClient, id: string): Promise<unknown> {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: cancellationKeys.queues() }),
    queryClient.invalidateQueries({ queryKey: cancellationKeys.count() }),
    queryClient.invalidateQueries({ queryKey: cancellationKeys.review(id) }),
  ]);
}

function decisionCallbacks(queryClient: QueryClient, id: string) {
  return {
    onSuccess: async (review: CancellationReview) => {
      queryClient.setQueryData(cancellationKeys.review(id), review);
      await invalidateAll(queryClient, id);
    },
    // 409: the request changed under the admin (withdrawn, lapsed, decided).
    onError: async (error: unknown) => {
      if (parseApiError(error).status === 409) await invalidateAll(queryClient, id);
    },
  };
}

export function useApproveCancellation(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => approveCancellationRequest(id),
    ...decisionCallbacks(queryClient, id),
  });
}

export function useRejectCancellation(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (note: string) => rejectCancellationRequest(id, note),
    ...decisionCallbacks(queryClient, id),
  });
}
