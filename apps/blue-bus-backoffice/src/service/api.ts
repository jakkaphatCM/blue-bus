import axios from "axios";
import { apiBaseURL } from "@/lib/api-base";
import { getAccessToken, setAccessToken } from "./token-store";
import { pendingRefreshError, unauthorizedAction } from "./unauthorized-action";

// Relative base ("/", the default): the browser calls its own origin and Next
// rewrites /api/v1 to the API; the server side uses the absolute proxy target.
const baseURL = apiBaseURL(
  {
    publicBase: process.env.NEXT_PUBLIC_API_BASE_URL,
    proxyTarget: process.env.API_PROXY_TARGET,
  },
  typeof window === "undefined",
);

/**
 * Shared singleton axios instance — the only place the app touches the
 * transport layer (fetching-decision.md).
 *
 * Auth model (Next.js per fetching-decision.md): Auth.js owns the backend
 * access token on the session; interceptors read it isomorphically and drive
 * the 401 → refresh → retry-once flow on the client.
 */
export const api = axios.create({
  baseURL,
  timeout: 10_000,
});

// Re-exported so code outside the service layer can inspect errors thrown by
// `api` without importing axios (eslint import seam).
export { isAxiosError } from "axios";

// Track our one-time retry on the request config without leaking `any`.
declare module "axios" {
  interface InternalAxiosRequestConfig {
    _retry?: boolean;
  }

  interface AxiosRequestConfig {
    /**
     * Leave the request's auth to the caller: no session token is injected
     * and a 401 is not treated as an expired session. Used by the Auth.js
     * server calls in src/auth.ts (login, refresh, logout),
     * which run inside auth() and must not call auth() again.
     */
    skipAuth?: boolean;
  }
}

// Isomorphic session-token reader.
// Server: lazy-imports auth() to keep it out of the client bundle.
// Client: reads the in-memory store written by AccessTokenSync — no async
//         getSession() network call per request.
async function getSessionAccessToken(): Promise<string | undefined> {
  if (typeof window === "undefined") {
    const { auth } = await import("@/auth");
    const session = await auth();
    return session?.accessToken;
  }
  return getAccessToken();
}

api.interceptors.request.use(async (config) => {
  if (config.skipAuth) return config;
  const token = await getSessionAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

interface RefreshedSession {
  token: string | undefined;
  /** The server's refresh failed transiently (`session.refreshPending`). */
  pending: boolean;
}

// Single-flight refresh: concurrent 401s share one /api/auth/session
// round-trip (which runs the Auth.js jwt callback — the refresh seam in
// src/auth.ts). Resolves to the session's token (undefined if the session
// is dead) and whether its refresh is still pending.
let refreshPromise: Promise<RefreshedSession> | null = null;

async function refreshSession(): Promise<RefreshedSession> {
  refreshPromise ??= (async () => {
    const { getSession } = await import("next-auth/react");
    const session = await getSession();
    const token = session?.accessToken;
    setAccessToken(token);
    return { token, pending: session?.refreshPending === true };
  })().finally(() => {
    refreshPromise = null;
  });
  return refreshPromise;
}

async function endSession(): Promise<void> {
  setAccessToken(undefined);
  const { signOut } = await import("next-auth/react");
  // D12: back to the current page after signing in again.
  const callbackUrl = encodeURIComponent(location.pathname + location.search);
  await signOut({ redirectTo: `/login?callbackUrl=${callbackUrl}` });
}

api.interceptors.response.use(
  (response) => response,
  async (error: unknown) => {
    // Server-side and non-401 errors just reject — on the server the Auth.js
    // jwt callback owns refresh; only the client drives interactive recovery.
    if (
      !axios.isAxiosError(error) ||
      error.response?.status !== 401 ||
      typeof window === "undefined" ||
      !error.config ||
      error.config.skipAuth
    ) {
      throw error;
    }
    // 401 = bad access token (403 is authorization): refresh once, retry
    // once; a second 401 means the session is dead. A refresh the server
    // could not finish (API unreachable) fails only this request: signing
    // out would end a live session, and the next request refreshes again.
    const config = error.config;
    const refreshed = config._retry ? { token: undefined, pending: false } : await refreshSession();
    switch (unauthorizedAction({ retried: config._retry === true, ...refreshed })) {
      case "signOut":
        await endSession();
        throw error;
      case "fail":
        throw pendingRefreshError(error);
      case "retry":
        config._retry = true;
        return api(config);
    }
  },
);
