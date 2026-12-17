// Maps API and Auth.js codes to message keys. Only codes listed here are
// translated; anything else gets a generic message, so a crafted `?error=`
// value is never echoed and a new API code never shows a raw key.

const API_ERROR_CODES = new Set([
  "VALIDATION_FAILED",
  "EMAIL_TAKEN",
  "INVALID_CREDENTIALS",
  "RATE_LIMITED",
  "CURRENT_PASSWORD_INVALID",
  "PASSWORD_NOT_SET",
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
  "TRIP_NOT_FOUND",
  "TRIP_NOT_BOOKABLE",
  "SEATS_UNAVAILABLE",
  "HOLD_NOT_FOUND",
  "HOLD_EXPIRED",
  "BOOKING_NOT_FOUND",
  "ORDER_NOT_FOUND",
  "PENDING_BOOKING_EXISTS",
  "BOOKING_NOT_PAYABLE",
  "PAYMENT_IN_PROGRESS",
  "INVALID_SIGNATURE",
  "TICKETS_NOT_AVAILABLE",
  "CANCELLATION_NOT_ALLOWED",
  "CANCELLATION_REQUIRES_REQUEST",
  "CANCELLATION_REQUEST_EXISTS",
  "CANCELLATION_REQUEST_NOT_PENDING",
  "CANCELLATION_REQUEST_NOT_FOUND",
  "ENDPOINT_NOT_FOUND",
  "NOT_FOUND",
  "METHOD_NOT_ALLOW",
  "SERVICE_UNAVAILABLE",
]);

const FIELD_ERROR_CODES = new Set([
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
  "SAME_AS_ORIGIN",
  "STATION_NOT_FOUND",
  "DATE_IN_PAST",
  "RETURN_BEFORE_DEPART",
  "SEAT_UNAVAILABLE",
  "SEAT_NOT_FOUND",
  "SEAT_COUNT_MISMATCH",
  "INVALID_RETURN_TRIP",
  "INVALID_NAME",
  "INVALID_PHONE",
  "CURRENT_PASSWORD_INVALID",
  "INVALID_ID_NUMBER",
  "SEATS_MISMATCH",
  "TRIP_NOT_FOUND",
  "TRIP_NOT_BOOKABLE",
  "BOOKING_NOT_PAYABLE",
  "PENDING_BOOKING_EXISTS",
  "PAYMENT_IN_PROGRESS",
  "CANCELLATION_BLOCKED",
  // Client-only: the card form's expiry is in the past (Omise card form).
  "CARD_EXPIRED",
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
