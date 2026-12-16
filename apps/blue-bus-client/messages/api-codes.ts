// Codes in apps/blue-bus-api/docs/error-codes.json that this app never shows,
// so the messages test does not ask for copy. Everything else in that file
// needs `errors.<code>` / `fieldErrors.<code>` in th.json and en.json. When
// in doubt a code gets copy rather than an entry here.

export const CLIENT_IGNORED_ERRORS: readonly string[] = [
  // Bus management and bus images: Admin-only routes.
  "BUS_IMAGE_INVALID",
  "BUS_IMAGE_LIMIT",
  "BUS_IMAGE_NOT_FOUND",
  "BUS_IMAGE_UPLOAD_NOT_FOUND",
  "BUS_INACTIVE",
  "BUS_LAYOUT_LOCKED",
  "BUS_NOT_DELETABLE",
  "BUS_NOT_FOUND",
  "BUS_PLATE_TAKEN",
  // Route and station catalogue writes: Admin-only routes.
  "ROUTE_EXISTS",
  "ROUTE_INACTIVE",
  "ROUTE_NOT_DEACTIVATABLE",
  "ROUTE_NOT_DELETABLE",
  "ROUTE_NOT_FOUND",
  "ROUTE_STATIONS_LOCKED",
  "ROUTE_STATION_INACTIVE",
  "STATION_NAME_TAKEN",
  "STATION_NOT_DEACTIVATABLE",
  "STATION_NOT_DELETABLE",
  "STATION_NOT_FOUND",
  // Timetable and trip operations: Admin-only routes.
  "SCHEDULE_BUS_CONFLICT",
  "SCHEDULE_NOT_FOUND",
  "TRIP_BUS_OVERLAP",
  "TRIP_NOT_CANCELLABLE",
  "TRIP_NOT_DELETABLE",
  "TRIP_NOT_EDITABLE",
  "TRIP_STATUS_INVALID",
  // Staff accounts and trip assignment: Admin-only routes.
  "STAFF_INACTIVE",
  "STAFF_NOT_FOUND",
  "STATION_NOT_ASSIGNABLE",
  "TRIP_NOT_ASSIGNABLE",
  // Object storage is reached only by Admin bus-image uploads; the public seat map reads the DB.
  "STORAGE_UNAVAILABLE",
];

export const CLIENT_IGNORED_FIELDS: readonly string[] = [
  // Admin catalogue, bus and image forms.
  "CATALOGUE_BLOCKED",
  "CONTENT_MISMATCH",
  "LIMIT_REACHED",
  "NAME_TAKEN",
  "PLATE_TAKEN",
  "ROUTE_EXISTS",
  "STATION_INACTIVE",
  "TOO_LARGE",
  "UNSUPPORTED_TYPE",
  // Admin trip operations, timetable and staff assignment.
  "BEFORE_HOLD_DEADLINE",
  "DATE_MOVE_LOCKED",
  "FIELD_LOCKED",
  "RETURN_ORDER",
  "SCHEDULE_BUS_CONFLICT",
  "TRIP_NOT_ASSIGNABLE",
  "TRIP_NOT_DELETABLE",
  "TRIP_STATUS_STEP",
  "UNKNOWN_SEAT",
];
