import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import type { StationDetail } from "../types";
import { refusalText, stationRoutesHref } from "./station-status";

// The station as the hooks refetched it after the refusal.
const station: StationDetail = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2",
  status: "active",
  activeRouteCount: 6,
  routes: [],
  deactivate: { allowed: false, reason: "has_active_routes", activeRouteCount: 6 },
  delete: {
    allowed: false,
    reason: "home_station",
    routeCount: 0,
    homeStaff: [
      { id: "u1", name: "วิภา สุขใจ" },
      { id: "u2", name: "สมชาย ใจดี" },
    ],
  },
};

describe("refusalText", () => {
  it("names a catalogue block's reason, counted on the refetched station", () => {
    const deactivate: ApiError = {
      status: 409,
      code: "STATION_NOT_DEACTIVATABLE",
      fields: [
        { field: "station", code: "CATALOGUE_BLOCKED", params: { reason: "has_active_routes" } },
      ],
    };
    expect(refusalText(deactivate, station)).toEqual({
      kind: "reason",
      key: "catalogue.blockReason.has_active_routes",
      count: 6,
    });
    const del: ApiError = {
      status: 409,
      code: "STATION_NOT_DELETABLE",
      fields: [{ field: "station", code: "CATALOGUE_BLOCKED", params: { reason: "home_station" } }],
    };
    expect(refusalText(del, station)).toEqual({
      kind: "reason",
      key: "catalogue.blockReason.home_station",
      count: 2,
    });
  });

  it("says the page was updated for a 404 or 409 without a known reason", () => {
    expect(refusalText({ status: 404, code: "STATION_NOT_FOUND", fields: [] }, station)).toEqual({
      kind: "code",
      key: "errors.STATION_NOT_FOUND",
      refreshed: true,
    });
    const noReason: ApiError = {
      status: 409,
      code: "STATION_NOT_DELETABLE",
      fields: [{ field: "station", code: "CATALOGUE_BLOCKED" }],
    };
    expect(refusalText(noReason, station)).toEqual({
      kind: "code",
      key: "errors.STATION_NOT_DELETABLE",
      refreshed: true,
    });
  });

  it("is the generic message for any other error", () => {
    expect(refusalText({ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] }, station)).toEqual({
      kind: "code",
      key: "errors.INTERNAL_SERVER_ERROR",
      refreshed: false,
    });
    expect(refusalText({ status: 500, code: "SOMETHING_NEW", fields: [] }, station)).toEqual({
      kind: "code",
      key: "errors.INTERNAL_SERVER_ERROR",
      refreshed: false,
    });
  });
});

describe("stationRoutesHref", () => {
  it("searches the route list by the station's Thai name, encoded", () => {
    expect(stationRoutesHref({ nameTh: "บขส. 2 & ใหม่" })).toBe(
      `/admin/routes?q=${encodeURIComponent("บขส. 2 & ใหม่").replace(/%20/g, "+")}`,
    );
  });
});
