// Server-safe entry point of the auth feature: types, transport and pure
// helpers only, no React components. src/auth.ts, src/next-auth.d.ts and
// src/proxy.ts import from here so the Auth.js route handler and the proxy
// never pull the "use client" components into their module graph.
// index.ts re-exports all of this.
export type { AuthUser, BackendSession, SessionJwtFields } from "./types";
export { loginRequest, logoutRequest, refreshRequest } from "./api/auth-api";
export { applyProfileUpdate } from "./utils/profile-update";
export { needsRefresh, toJwtFields } from "./utils/session-tokens";
export {
  isTransientRefreshError,
  nextToken,
  shouldEndSession,
  type NextTokenInput,
} from "./utils/next-token";
export { createKeyedSingleFlight, type SingleFlightEntry } from "./utils/single-flight";
export { API_ERROR_CODES, FIELD_ERROR_CODES } from "./utils/error-messages";
export { homePathFor, isBackofficeSession, isSignedIn } from "./utils/session-state";
export { proxyDecision, type ProxyDecision } from "./utils/proxy-decision";
export { safeCallbackUrl } from "./utils/callback-url";
export { loginRedirectPath } from "./utils/login-redirect";
