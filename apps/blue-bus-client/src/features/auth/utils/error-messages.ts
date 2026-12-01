// Maps API and Auth.js codes to message keys. Only codes listed here are
// translated; anything else gets a generic message, so a crafted `?error=`
// value is never echoed and a new API code never shows a raw key.

const API_ERROR_CODES = new Set([
  "VALIDATION_FAILED",
  "EMAIL_TAKEN",
  "INVALID_CREDENTIALS",
  "ACCOUNT_DISABLED",
  "GOOGLE_TOKEN_INVALID",
  "GOOGLE_NOT_ALLOWED_FOR_ROLE",
  "GOOGLE_ACCOUNT_CONFLICT",
  "REFRESH_TOKEN_INVALID",
  "RESET_TOKEN_INVALID",
  "UNAUTHORIZED",
  "FORBIDDEN",
  "BAD_REQUEST",
  "INTERNAL_SERVER_ERROR",
]);

const FIELD_ERROR_CODES = new Set([
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
]);

// Auth.js error types that mean the visitor backed out of Google: denied
// consent arrives as OAuthCallbackError, a refusing signIn callback as
// AccessDenied (see pages in src/auth.ts).
const GOOGLE_CANCELLED = new Set(["OAuthCallbackError", "AccessDenied"]);

export function errorMessageKey(code: string): string {
  return `errors.${API_ERROR_CODES.has(code) ? code : "INTERNAL_SERVER_ERROR"}`;
}

export function fieldErrorMessageKey(code: string): string {
  return `fieldErrors.${FIELD_ERROR_CODES.has(code) ? code : "INVALID_VALUE"}`;
}

export interface LoginNotice {
  tone: "error" | "warn" | "success";
  key: string;
}

/** The alert /login shows for its `?error=` and `?reset=` query values. */
export function loginQueryNotice(query: {
  error?: string;
  reset?: string;
}): LoginNotice | undefined {
  if (query.error) {
    if (GOOGLE_CANCELLED.has(query.error)) return { tone: "warn", key: "auth.google.denied" };
    return { tone: "error", key: errorMessageKey(query.error) };
  }
  if (query.reset === "1") return { tone: "success", key: "auth.reset.success" };
  return undefined;
}
