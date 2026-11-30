import { QueryClient } from "@tanstack/react-query";

// Team defaults per fetching-decision.md — tune per project, in one place.
export function makeQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 60_000,
        gcTime: 600_000,
        retry: 1,
        refetchOnWindowFocus: false,
      },
    },
  });
}
