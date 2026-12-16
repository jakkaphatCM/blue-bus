import { describe, expect, it } from "vitest";
import type { PickerTrip, StaffMember, StationOption } from "../types";
import {
  filterStations,
  filterTrips,
  filterTripsByProvince,
  tripProvinces,
  homeStationSummary,
  pickerRowState,
  todayInBangkok,
  writeErrorView,
} from "./staff";

const st = (nameTh: string, province: string, nameEn: string | null = null) => ({
  id: nameTh,
  nameTh,
  nameEn,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});

function trip(over: Partial<PickerTrip> = {}): PickerTrip {
  return {
    id: "t1",
    departureAt: "2026-12-07T06:00:00Z",
    arrivalAt: "2026-12-07T10:00:00Z",
    status: "scheduled",
    origin: st("หมอชิต 2", "กรุงเทพมหานคร"),
    destination: st("อาเขต", "เชียงใหม่", "Arcade"),
    busPlate: "10-1234",
    assignable: true,
    notAssignableReason: null,
    assigned: false,
    coveredByHomeStation: false,
    ...over,
  };
}

describe("pickerRowState", () => {
  it("offers assign for a free assignable trip", () => {
    expect(pickerRowState(trip())).toBe("assign");
  });
  it("assigned", () => {
    expect(pickerRowState(trip({ assigned: true }))).toBe("assigned");
  });
  it("covered by a home station", () => {
    expect(pickerRowState(trip({ coveredByHomeStation: true }))).toBe("covered");
  });
  it("unavailable when not assignable", () => {
    expect(pickerRowState(trip({ assignable: false, notAssignableReason: "cancelled" }))).toBe(
      "unavailable",
    );
  });
  it("assigned wins over covered and unavailable", () => {
    expect(
      pickerRowState(trip({ assigned: true, coveredByHomeStation: true, assignable: false })),
    ).toBe("assigned");
  });
  it("covered wins over unavailable", () => {
    expect(pickerRowState(trip({ coveredByHomeStation: true, assignable: false }))).toBe("covered");
  });
});

describe("filterTrips", () => {
  const trips = [
    trip({ id: "a" }),
    trip({ id: "b", origin: st("บขส. 1", "เชียงราย"), destination: st("หมอชิต 2", "กรุงเทพมหานคร") }),
    trip({ id: "c", origin: st("บขส. 3", "ขอนแก่น"), destination: st("บขส. 2", "นครราชสีมา") }),
  ];
  it("matches origin or destination and ignores surrounding spaces", () => {
    expect(filterTrips(trips, "  เชียง ").map((t) => t.id)).toEqual(["a", "b"]);
  });
  it("returns everything for an empty query", () => {
    expect(filterTrips(trips, "   ")).toHaveLength(3);
  });
  it("is case-insensitive in the en locale", () => {
    expect(filterTrips(trips, "ARCADE", "en").map((t) => t.id)).toEqual(["a"]);
  });
});

describe("filterStations", () => {
  const options: StationOption[] = [
    st("อาเขต", "เชียงใหม่"),
    st("บขส. 1", "เชียงราย"),
    st("บขส. 3", "ขอนแก่น"),
  ];
  it("matches province or name", () => {
    expect(filterStations(options, "เชียง").map((o) => o.nameTh)).toEqual(["อาเขต", "บขส. 1"]);
    expect(filterStations(options, "บขส. 3")).toHaveLength(1);
  });
  it("returns all for an empty query", () => {
    expect(filterStations(options, "")).toHaveLength(3);
  });
});

describe("homeStationSummary", () => {
  const base: StaffMember = {
    id: "s1",
    name: "x",
    email: "x@y.z",
    preset: "checker",
    status: "active",
    homeStations: [],
    upcomingTrips: 0,
  };
  it("is all for a supervisor", () => {
    expect(homeStationSummary({ ...base, preset: "supervisor" })).toBe("all");
  });
  it("is none for a checker without stations", () => {
    expect(homeStationSummary(base)).toBe("none");
  });
  it("lists the labels otherwise", () => {
    const hs = { station: st("หมอชิต 2", "กรุงเทพมหานคร"), assignedAt: "", assignedBy: null };
    expect(homeStationSummary({ ...base, homeStations: [hs] })).toEqual(["กรุงเทพมหานคร (หมอชิต 2)"]);
  });
});

describe("todayInBangkok", () => {
  it("rolls over at Bangkok midnight", () => {
    expect(todayInBangkok(new Date("2026-12-06T17:30:00Z"))).toBe("2026-12-07");
    expect(todayInBangkok(new Date("2026-12-06T16:30:00Z"))).toBe("2026-12-06");
  });
});

describe("writeErrorView", () => {
  it("names the reason when a trip is no longer assignable", () => {
    expect(
      writeErrorView({
        status: 409,
        code: "TRIP_NOT_ASSIGNABLE",
        fields: [{ field: "tripId", code: "TRIP_NOT_ASSIGNABLE", params: { reason: "cancelled" } }],
      }),
    ).toEqual({ kind: "notAssignable", reason: "cancelled" });
  });

  it("falls back to the code when the reason is missing or unknown", () => {
    expect(writeErrorView({ status: 409, code: "TRIP_NOT_ASSIGNABLE", fields: [] })).toEqual({
      kind: "code",
      code: "TRIP_NOT_ASSIGNABLE",
      refreshed: true,
    });
    expect(
      writeErrorView({
        status: 409,
        code: "TRIP_NOT_ASSIGNABLE",
        fields: [{ field: "tripId", code: "X", params: { reason: "gone" } }],
      }),
    ).toMatchObject({ kind: "code" });
  });

  it("marks 404 and 409 as refreshed and other failures as not", () => {
    expect(writeErrorView({ status: 404, code: "STATION_NOT_FOUND", fields: [] })).toEqual({
      kind: "code",
      code: "STATION_NOT_FOUND",
      refreshed: true,
    });
    expect(writeErrorView({ status: 409, code: "STAFF_INACTIVE", fields: [] })).toMatchObject({
      refreshed: true,
    });
    expect(writeErrorView({ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] })).toEqual({
      kind: "code",
      code: "INTERNAL_SERVER_ERROR",
      refreshed: false,
    });
  });
});

describe("province filters", () => {
  const trips = [
    trip({ id: "a", origin: st("หมอชิต 2", "กรุงเทพมหานคร"), destination: st("บขส. 3", "ขอนแก่น") }),
    trip({ id: "b", origin: st("บขส. 1", "เชียงราย"), destination: st("หมอชิต 2", "กรุงเทพมหานคร") }),
    trip({ id: "c", origin: st("เอกมัย", "กรุงเทพมหานคร"), destination: st("พัทยา", "ชลบุรี") }),
  ];

  it("lists each province of a side once, in Thai order", () => {
    expect(tripProvinces(trips, "origin")).toEqual(["กรุงเทพมหานคร", "เชียงราย"]);
    expect(tripProvinces(trips, "destination")).toEqual(["กรุงเทพมหานคร", "ขอนแก่น", "ชลบุรี"]);
  });
  it("keeps trips matching both sides; an empty side keeps all", () => {
    expect(filterTripsByProvince(trips, "กรุงเทพมหานคร", undefined).map((t) => t.id)).toEqual([
      "a",
      "c",
    ]);
    expect(filterTripsByProvince(trips, "กรุงเทพมหานคร", "ชลบุรี").map((t) => t.id)).toEqual(["c"]);
    expect(filterTripsByProvince(trips, undefined, undefined)).toHaveLength(3);
  });
});
