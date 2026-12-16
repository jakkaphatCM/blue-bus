import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import type { RouteDetail } from "../types";
import { routeRefusal } from "./route-status";

const route: RouteDetail = {
  id: "r1",
  origin: {
    id: "s1",
    nameTh: "หมอชิต 2",
    nameEn: null,
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "a",
  },
  destination: {
    id: "s2",
    nameTh: "อาเขต",
    nameEn: null,
    province: "เชียงใหม่",
    provinceEn: null,
    address: "b",
  },
  status: "inactive",
  usable: false,
  reverse: null,
  stationsEditable: false,
  deactivate: { allowed: true, reason: null, activeSchedules: [], upcomingTrips: [] },
  delete: { allowed: false, reason: "has_trips", tripCount: 4, scheduleCount: 0 },
};

const err = (code: string, status: number, fields: ApiError["fields"] = []): ApiError => ({
  status,
  code,
  fields,
});

describe("routeRefusal", () => {
  it("names the inactive origin from the field", () => {
    const refusal = routeRefusal(
      err("ROUTE_STATION_INACTIVE", 409, [{ field: "originId", code: "STATION_INACTIVE" }]),
      route,
    );
    expect(refusal).toEqual({ kind: "stationInactive", end: "origin", station: route.origin });
  });

  it("names the inactive destination from the field", () => {
    const refusal = routeRefusal(
      err("ROUTE_STATION_INACTIVE", 409, [{ field: "destinationId", code: "STATION_INACTIVE" }]),
      route,
    );
    expect(refusal).toEqual({
      kind: "stationInactive",
      end: "destination",
      station: route.destination,
    });
  });

  it("falls back to the code without the refresh note when the field is missing", () => {
    expect(routeRefusal(err("ROUTE_STATION_INACTIVE", 409), route)).toEqual({
      kind: "code",
      code: "ROUTE_STATION_INACTIVE",
      refreshed: false,
    });
  });

  it("counts a catalogue block on the route", () => {
    const refusal = routeRefusal(
      err("ROUTE_NOT_DELETABLE", 409, [
        { field: "route", code: "CATALOGUE_BLOCKED", params: { reason: "has_trips" } },
      ]),
      route,
    );
    expect(refusal).toEqual({ kind: "block", reason: "has_trips", count: 4 });
  });

  it("adds the refresh note to another 404 or 409", () => {
    expect(routeRefusal(err("ROUTE_NOT_FOUND", 404), route)).toEqual({
      kind: "code",
      code: "ROUTE_NOT_FOUND",
      refreshed: true,
    });
  });

  it("shows a network error without the refresh note", () => {
    expect(routeRefusal(err("INTERNAL_SERVER_ERROR", 0), route)).toEqual({
      kind: "code",
      code: "INTERNAL_SERVER_ERROR",
      refreshed: false,
    });
  });
});
