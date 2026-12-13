import { describe, expect, it } from "vitest";
import type { ApiError } from "./api-error";
import { blockReasonKey, catalogueBlockReason } from "./catalogue-block";

describe("blockReasonKey", () => {
  it.each([
    "has_active_routes",
    "has_routes",
    "home_station",
    "has_active_schedules",
    "has_upcoming_trips",
    "has_trips",
    "has_schedules",
  ])("maps the reason %s to its own sentence", (reason) => {
    expect(blockReasonKey(reason)).toBe(`catalogue.blockReason.${reason}`);
  });

  it("falls back to the generic sentence for an unknown or missing reason", () => {
    expect(blockReasonKey("something_new")).toBe("catalogue.blockReason.unknown");
    expect(blockReasonKey(null)).toBe("catalogue.blockReason.unknown");
  });
});

describe("catalogueBlockReason", () => {
  it("reads the reason of a station refusal", () => {
    const error: ApiError = {
      status: 409,
      code: "STATION_NOT_DELETABLE",
      fields: [{ field: "station", code: "CATALOGUE_BLOCKED", params: { reason: "home_station" } }],
    };
    expect(catalogueBlockReason(error)).toBe("home_station");
  });

  it("reads the reason of a route refusal", () => {
    const error: ApiError = {
      status: 409,
      code: "ROUTE_STATIONS_LOCKED",
      fields: [{ field: "route", code: "CATALOGUE_BLOCKED", params: { reason: "has_trips" } }],
    };
    expect(catalogueBlockReason(error)).toBe("has_trips");
  });

  it("is null for any other error", () => {
    const error: ApiError = {
      status: 409,
      code: "STATION_NAME_TAKEN",
      fields: [{ field: "nameTh", code: "NAME_TAKEN" }],
    };
    expect(catalogueBlockReason(error)).toBeNull();
    expect(
      catalogueBlockReason({
        status: 409,
        code: "ROUTE_NOT_DELETABLE",
        fields: [{ field: "route", code: "CATALOGUE_BLOCKED" }],
      }),
    ).toBeNull();
  });
});
