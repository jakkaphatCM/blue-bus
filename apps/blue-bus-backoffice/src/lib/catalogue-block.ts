import type { ApiError } from "./api-error";

// The refusal reasons of station and route deactivate / delete / station change
// (CATALOGUE_BLOCKED). Shared by the station and route pages.
const BLOCK_REASONS: ReadonlySet<string> = new Set([
  "has_active_routes",
  "has_routes",
  "home_station",
  "has_active_schedules",
  "has_upcoming_trips",
  "has_trips",
  "has_schedules",
]);

/** The message key of a refusal reason; an unknown or missing reason gets the generic sentence. */
export function blockReasonKey(reason: string | null): string {
  return `catalogue.blockReason.${reason !== null && BLOCK_REASONS.has(reason) ? reason : "unknown"}`;
}

/**
 * The reason of a catalogue refusal (409 `STATION_NOT_DELETABLE`, `ROUTE_STATIONS_LOCKED`, …):
 * the field with code `CATALOGUE_BLOCKED` carries it in `params.reason`.
 */
export function catalogueBlockReason(error: ApiError): string | null {
  const reason = error.fields.find((f) => f.code === "CATALOGUE_BLOCKED")?.params?.reason;
  return typeof reason === "string" ? reason : null;
}
