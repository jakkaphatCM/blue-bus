// Maps API codes to message keys. Only codes listed here are translated;
// anything else gets a generic message, so a crafted `?error=` value is never
// echoed and a new API code never shows a raw key.

export const API_ERROR_CODES: ReadonlySet<string> = new Set([
  "VALIDATION_FAILED",
  "INVALID_CREDENTIALS",
  "RATE_LIMITED",
  "ACCOUNT_DISABLED",
  "REFRESH_TOKEN_INVALID",
  "RESET_TOKEN_INVALID",
  "UNAUTHORIZED",
  "FORBIDDEN",
  "BAD_REQUEST",
  "INTERNAL_SERVER_ERROR",
  "CANCELLATION_NOT_ALLOWED",
  "CANCELLATION_REQUEST_NOT_PENDING",
  "CANCELLATION_REQUEST_NOT_FOUND",
  "EMAIL_TAKEN",
  "STAFF_NOT_FOUND",
  "STAFF_INACTIVE",
  "STATION_NOT_FOUND",
  "STATION_NOT_ASSIGNABLE",
  "TRIP_NOT_FOUND",
  "BOOKING_NOT_FOUND",
  "TRIP_NOT_ASSIGNABLE",
  "SCHEDULE_NOT_FOUND",
  "SCHEDULE_BUS_CONFLICT",
  "ROUTE_NOT_FOUND",
  "ROUTE_INACTIVE",
  "BUS_NOT_FOUND",
  "BUS_INACTIVE",
  "TRIP_BUS_OVERLAP",
  "TRIP_NOT_EDITABLE",
  "TRIP_STATUS_INVALID",
  "TRIP_NOT_CANCELLABLE",
  "TRIP_NOT_DELETABLE",
  "SEATS_UNAVAILABLE",
  "STATION_NAME_TAKEN",
  "STATION_NOT_DEACTIVATABLE",
  "STATION_NOT_DELETABLE",
  "ROUTE_EXISTS",
  "ROUTE_STATION_INACTIVE",
  "ROUTE_NOT_DEACTIVATABLE",
  "ROUTE_NOT_DELETABLE",
  "ROUTE_STATIONS_LOCKED",
  "BUS_PLATE_TAKEN",
  "BUS_LAYOUT_LOCKED",
  "BUS_NOT_DELETABLE",
  "BUS_IMAGE_LIMIT",
  "BUS_IMAGE_INVALID",
  "BUS_IMAGE_UPLOAD_NOT_FOUND",
  "BUS_IMAGE_NOT_FOUND",
  "STORAGE_UNAVAILABLE",
  "CURRENT_PASSWORD_INVALID",
  "PASSWORD_NOT_SET",
  "NOT_FOUND",
  "ENDPOINT_NOT_FOUND",
  "METHOD_NOT_ALLOW",
  "SERVICE_UNAVAILABLE",
  "TICKETS_NOT_AVAILABLE",
]);

export const FIELD_ERROR_CODES: ReadonlySet<string> = new Set([
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
  "DATE_IN_PAST",
  "SCHEDULE_BUS_CONFLICT",
  "FIELD_LOCKED",
  "DATE_MOVE_LOCKED",
  "BEFORE_HOLD_DEADLINE",
  "RETURN_ORDER",
  "TRIP_STATUS_STEP",
  "UNKNOWN_SEAT",
  "NAME_TAKEN",
  "ROUTE_EXISTS",
  "STATION_INACTIVE",
  "SAME_AS_ORIGIN",
  "PLATE_TAKEN",
  "UNSUPPORTED_TYPE",
  "TOO_LARGE",
  "LIMIT_REACHED",
  "CONTENT_MISMATCH",
  "INVALID_PHONE",
  "CURRENT_PASSWORD_INVALID",
  "STATION_NOT_FOUND",
  "TRIP_NOT_FOUND",
  "SEAT_UNAVAILABLE",
  "TRIP_NOT_ASSIGNABLE",
  "TRIP_NOT_DELETABLE",
]);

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
    if (query.error === "REFRESH_TOKEN_INVALID") {
      return { tone: "warn", key: "auth.login.sessionExpired" };
    }
    return { tone: "error", key: errorMessageKey(query.error) };
  }
  if (query.reset === "1") return { tone: "success", key: "auth.reset.success" };
  return undefined;
}
