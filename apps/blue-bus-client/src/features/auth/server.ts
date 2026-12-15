// Server-safe entry point of the auth feature: types, transport and pure
// helpers only, no React components. src/auth.ts, src/next-auth.d.ts and
// src/proxy.ts import from here so the Auth.js route handler and the proxy
// never pull the "use client" form components into their module graph.
// index.ts re-exports all of this plus the components for pages.
export type { AuthUser, BackendSession, SessionJwtFields } from "./types";
export {
  googleRequest,
  loginRequest,
  logoutRequest,
  refreshRequest,
  registerRequest,
} from "./api/auth-api";
export { needsRefresh, toJwtFields } from "./utils/session-tokens";
export {
  isTransientRefreshError,
  nextToken,
  shouldEndSession,
  type NextTokenInput,
} from "./utils/next-token";
export { applyProfileUpdate } from "./utils/profile-update";
export { createKeyedSingleFlight, type SingleFlightEntry } from "./utils/single-flight";
export { isSignedIn } from "@/lib/session-state";
export { safeCallbackUrl } from "./utils/callback-url";
