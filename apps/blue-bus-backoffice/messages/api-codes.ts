// Codes in apps/blue-bus-api/docs/error-codes.json that this app never shows,
// so the messages test does not ask for copy. Everything else in that file
// needs `errors.<code>` / `fieldErrors.<code>` in th.json and en.json, and a
// place in the runtime allow-lists. When in doubt a code gets copy rather than
// an entry here.

export const BACKOFFICE_IGNORED_ERRORS: readonly string[] = [
  // Customer sign-in and registration (Google, one email per account): the backoffice has no such flow.
  "GOOGLE_ACCOUNT_CONFLICT",
  "GOOGLE_NOT_ALLOWED_FOR_ROLE",
  "GOOGLE_TOKEN_INVALID",
  // Seat holds, orders and customer payments: customer-only routes.
  "BOOKING_NOT_PAYABLE",
  "HOLD_EXPIRED",
  "HOLD_NOT_FOUND",
  "ORDER_NOT_FOUND",
  "PAYMENT_IN_PROGRESS",
  "PENDING_BOOKING_EXISTS",
  "TRIP_NOT_BOOKABLE",
  // Customer cancellation requests: customer-only routes (Admin reviews and cancels through other codes).
  "CANCELLATION_REQUEST_EXISTS",
  "CANCELLATION_REQUIRES_REQUEST",
  // Payment callback: called by the API itself, never by a browser.
  "INVALID_SIGNATURE",
];

export const BACKOFFICE_IGNORED_FIELDS: readonly string[] = [
  // Passenger details, seats and the return trip of a booking: checkout is customer-only.
  "INVALID_ID_NUMBER",
  "INVALID_NAME",
  "INVALID_RETURN_TRIP",
  "SEATS_MISMATCH",
  "SEAT_COUNT_MISMATCH",
  "SEAT_NOT_FOUND",
  // Holds, orders and customer payments and cancellation: customer-only routes.
  "BOOKING_NOT_PAYABLE",
  "CANCELLATION_BLOCKED",
  "PAYMENT_IN_PROGRESS",
  "PENDING_BOOKING_EXISTS",
  "TRIP_NOT_BOOKABLE",
  // The refusal reason arrives in params and is worded by catalogue.blockReason.* / buses.blockReason.*.
  "CATALOGUE_BLOCKED",
];
