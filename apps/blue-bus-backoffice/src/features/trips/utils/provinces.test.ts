import { describe, expect, it } from "vitest";
import type { AdminRoute, Schedule, StationRef } from "../types";
import {
  destinationProvinces,
  filterProvinces,
  groupByOriginProvince,
  routesTo,
  routeTitleUnderProvince,
} from "./provinces";

function st(id: string, province: string, nameTh = "บขส."): StationRef {
  return { id, nameTh, nameEn: null, province, provinceEn: null, address: "ถนนทดสอบ" };
}

function route(id: string, origin: StationRef, destination: StationRef): AdminRoute {
  return { id, origin, destination, status: "active", usable: true };
}

function slot(routeId: string, origin: StationRef, gaps: number): Schedule {
  return {
    id: `s-${routeId}-${String(gaps)}`,
    route: { id: routeId, origin, destination: st("x", "ภูเก็ต"), active: true },
    departureTime: "08:00",
    arrivalTime: "10:00",
    durationMinutes: 120,
    arrivesNextDay: false,
    weekdays: [1],
    tripsPerWeek: 1,
    bus: {
      id: "b",
      plate: "10-1003 กรุงเทพมหานคร",
      type: "standard",
      capacity: 40,
      status: "active",
    },
    price: "100.00",
    active: true,
    gaps: Array.from({ length: gaps }, () => ({ date: "2026-12-12", reason: "bus_busy" as const })),
    outdatedTrips: [],
  };
}

const bkk = st("o1", "กรุงเทพมหานคร", "หมอชิต 2");
const cnx = st("o2", "เชียงใหม่");
const cri = st("o3", "เชียงราย");
const kkn = st("o4", "ขอนแก่น");
const dest = st("d", "ภูเก็ต");

const routes = [
  route("r1", cnx, dest),
  route("r2", bkk, dest),
  route("r3", cri, dest),
  route("r4", kkn, dest),
  route("r5", bkk, cnx),
];

describe("groupByOriginProvince", () => {
  it("pins a province with a gap and sorts the rest in Thai order", () => {
    const schedules = [slot("r2", bkk, 2), slot("r5", bkk, 0), slot("r1", cnx, 0)];
    const { pinned, rest } = groupByOriginProvince(routes, schedules);
    expect(pinned.map((g) => g.province)).toEqual(["กรุงเทพมหานคร"]);
    expect(rest.map((g) => g.province)).toEqual(["ขอนแก่น", "เชียงราย", "เชียงใหม่"]);
  });

  it("labels and sorts the groups by the English province in en, keeping the Thai value", () => {
    const en = (s: StationRef, provinceEn: string): StationRef => ({ ...s, provinceEn });
    const rs = [
      route("e1", en(cnx, "Chiang Mai"), dest),
      route("e2", en(kkn, "Khon Kaen"), dest),
      route("e3", en(bkk, "Bangkok"), dest),
    ];
    const { rest } = groupByOriginProvince(rs, [], "en");
    expect(rest.map((g) => [g.province, g.label])).toEqual([
      ["กรุงเทพมหานคร", "Bangkok"],
      ["เชียงใหม่", "Chiang Mai"],
      ["ขอนแก่น", "Khon Kaen"],
    ]);
    expect(filterProvinces(rest, "khon").map((g) => g.province)).toEqual(["ขอนแก่น"]);
  });

  it("counts slots and warning slots per province", () => {
    const schedules = [slot("r2", bkk, 2), slot("r5", bkk, 0), slot("r1", cnx, 0)];
    const { pinned } = groupByOriginProvince(routes, schedules);
    expect(pinned[0]).toMatchObject({ slotCount: 2, warningCount: 1 });
    expect(pinned[0]?.routes.map((r) => r.id)).toEqual(["r2", "r5"]);
  });

  it("pins nothing when no slot has a gap", () => {
    const { pinned, rest } = groupByOriginProvince(routes, []);
    expect(pinned).toEqual([]);
    expect(rest).toHaveLength(4);
  });
});

describe("filterProvinces", () => {
  it("keeps the matching provinces", () => {
    const { rest } = groupByOriginProvince(routes, []);
    expect(filterProvinces(rest, "เชียง").map((g) => g.province)).toEqual(["เชียงราย", "เชียงใหม่"]);
  });
  it("returns all on an empty query", () => {
    const { rest } = groupByOriginProvince(routes, []);
    expect(filterProvinces(rest, "  ")).toEqual(rest);
  });
});

describe("routeTitleUnderProvince", () => {
  it("shows the origin station name only, then the labelled destination", () => {
    expect(routeTitleUnderProvince(route("r2", bkk, dest))).toBe("หมอชิต 2 → ภูเก็ต (บขส.)");
  });
});

describe("destination filter", () => {
  const bkk = st("m", "กรุงเทพมหานคร");
  const routes = [
    route("a", bkk, st("p", "ภูเก็ต")),
    route("b", bkk, st("k", "ขอนแก่น")),
    route("c", bkk, st("p2", "ภูเก็ต")),
  ];

  it("lists each destination province once, in Thai order", () => {
    expect(destinationProvinces(routes)).toEqual(["ขอนแก่น", "ภูเก็ต"]);
    expect(destinationProvinces([])).toEqual([]);
  });
  it("keeps the routes ending in the province, or all without one", () => {
    expect(routesTo(routes, "ภูเก็ต").map((r) => r.id)).toEqual(["a", "c"]);
    expect(routesTo(routes, undefined)).toHaveLength(3);
  });
});
