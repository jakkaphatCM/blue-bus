# Fetch Client — Decision

## When to Use This Reference

- Trigger: adding any network call — new service function, query, mutation, SDK call.
- Use before writing a `fetch(...)` call or adding a data-fetching dependency.

## Decision

1. **Nothing specified** (no custom client/SDK mentioned)
   → **TanStack Query + Axios**: TanStack Query owns server state (caching, loading/error, invalidation) — this is the deeploy-lab default because it's what the team's real projects run on. **Axios** is the fetcher inside it (the `queryFn`/`mutationFn` body calls the shared `api` instance, not raw `fetch`).
   - Per action in `features/{x}/api/`: the transport fn and its query/mutation hook live together (e.g. `products-api.ts` + `use-products.ts`).
   - Co-locate a **query-key factory** with the hooks (`export const productKeys = { all: ["products"] as const, list: () => [...productKeys.all, "list"] as const }`) and invalidate through it on mutation success — never inline string keys at call sites.
   - Server data lives in the query cache only — never mirrored into a Context/store (see state-decision.md).

2. **Trivial or explicitly opted out** (a screen or two, no caching/invalidation needs, and the user said to skip the data layer)
   → Plain **axios** calls in the feature's `api/`, wrapped in a small hook. Re-run this decision the moment a second consumer of the same data appears.

3. **Data-layer specified WITH a custom client/SDK** (generated API client, GraphQL client, project-specific SDK)
   → Use that client/SDK as-is. Ignore axios — don't add a second fetch layer alongside an SDK that already owns the transport.

## Why Axios (not raw `fetch`)

- Axios request/response **interceptors** centralize cross-cutting concerns that raw `fetch` requires hand-rolled wrappers for:
  - **Auth injection**: attach the token on the request interceptor once, instead of threading headers through every call site.
  - **Retry**: handle transient failures (401 refresh-and-retry, 5xx backoff) on the response interceptor once, instead of per-call retry logic.
- This is the deeploy-lab default specifically because interceptors keep auth/retry logic in one place — not a general axios-vs-fetch preference.

## Rules & Constraints

- Don't add axios alongside an existing SDK/generated client — pick one transport layer per feature, not two.
- Don't reach for raw `fetch` when nothing is specified — axios is the default, not an option among equals.
- Data-layer libraries (TanStack Query, SWR) are orthogonal to the transport — they decide caching/refetch behavior, axios/SDK decides how the request actually goes out.

## Auth Transport — Decision (per stack)

Hard rule for both paths: **tokens never touch `localStorage`/`sessionStorage`.**

1. **Vite SPA** → **backend-set httpOnly cookie** + `withCredentials: true` on the
   axios instance. No token exists in JavaScript at all — no Authorization header,
   no token store. 401 handling: single-flight call to the backend's refresh
   endpoint → retry the failed request once (`_retry` flag via axios module
   augmentation) → a second 401 means the session is dead → route to login.
   CSRF: cookie auth requires the backend to pair `SameSite` (Lax/Strict) or a
   CSRF token header — confirm which with the BE team.

2. **Next.js** → **Auth.js (next-auth v5)**: the session owns the backend access
   token; the `jwt` callback is the only place that stores/refreshes it. Axios
   reads the token isomorphically (server: `auth()` lazy-imported; client: an
   in-memory store mirrored from the session during render) and drives the same
   single-flight 401 → refresh → retry-once flow via `getSession()`. Sign-out on
   dead session.

3. Both flows ship implemented in the matching template (`templates/frontend-vite`,
   `templates/frontend-next`, `src/service/api.ts`) with `SEAM:` comments marking
   the project-specific points (login endpoint, refresh endpoint, login route).

## Query-Client Defaults (the default data layer — case 1 above)

```ts
export function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 1000 * 60,
        gcTime: 1000 * 60 * 10,
        retry: 1,
        refetchOnWindowFocus: false,
      },
    },
  });
}
```

## Canonical Example — query + mutation per action

The shape every feature data layer follows (live, runnable versions of the query
half are in `templates/frontend-*/src/features/products/api/`):

```ts
// features/billing/api/refunds-api.ts — transport only, calls the shared client
import { api } from "@/service/api";
import { type Refund, type RefundInput } from "../types/refund";

export async function fetchRefunds(): Promise<Refund[]> {
  const response = await api.get<Refund[]>("/refunds");
  return response.data;
}

export async function createRefund(input: RefundInput): Promise<Refund> {
  const response = await api.post<Refund>("/refunds", input);
  return response.data;
}
```

```ts
// features/billing/api/use-refunds.ts — hooks + key factory together
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createRefund, fetchRefunds } from "./refunds-api";

export const refundKeys = {
  all: ["refunds"] as const,
  list: () => [...refundKeys.all, "list"] as const,
};

export function useRefunds() {
  return useQuery({ queryKey: refundKeys.list(), queryFn: fetchRefunds });
}

export function useCreateRefund() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createRefund,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: refundKeys.all }),
  });
}
```

- Components import the **hooks**, never the transport fns — loading/error state
  comes from `isPending`/`isError`, not hand-rolled `useState`.
- Mutations invalidate through the key factory (`refundKeys.all`) — never an
  inline `["refunds"]` at the call site.
- Form components consume the mutation per the canonical example in
  `forms-decision.md`.
