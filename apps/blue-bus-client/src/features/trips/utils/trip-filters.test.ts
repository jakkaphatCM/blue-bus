import { describe, expect, it } from "vitest";
import type { BusType, TripSummary } from "@/types/trip";
import {
  DEFAULT_FILTERS,
  type TripSort,
  activeFilterCount,
  applyFilters,
  clearFilters,
  effectiveFilters,
  readFilters,
  timeWindowOf,
  tripFacets,
  writeFilters,
  type TripFilters,
} from "./trip-filters";

const station = {
  id: "S",
  nameTh: "ก",
  nameEn: null,
  province: "ข",
  provinceEn: null,
  address: "ก road",
};

function trip(overrides: Partial<TripSummary> & { id: string }): TripSummary {
  return {
    departureAt: "2026-12-16T08:00:00+07:00",
    arrivalAt: "2026-12-16T14:00:00+07:00",
    price: "450.00",
    busType: "standard",
    layout: "2-2",
    origin: station,
    destination: station,
    seatsLeft: 10,
    capacity: 40,
    ...overrides,
  };
}

const f = (o: Partial<TripFilters>): TripFilters => ({ ...DEFAULT_FILTERS, ...o });
const ids = (ts: TripSummary[]) => ts.map((t) => t.id);

describe("timeWindowOf", () => {
  it("timeWindowOf edges", () => {
    const at = (hm: string) => timeWindowOf(`2026-12-16T${hm}:00+07:00`);
    expect(at("00:30")).toBe("night");
    expect(at("04:59")).toBe("night");
    expect(at("05:00")).toBe("morning");
    expect(at("11:59")).toBe("morning");
    expect(at("12:00")).toBe("afternoon");
    expect(at("16:59")).toBe("afternoon");
    expect(at("17:00")).toBe("evening");
    expect(at("20:59")).toBe("evening");
    expect(at("21:00")).toBe("night");
    expect(timeWindowOf("2026-12-15T22:30:00Z")).toBe("morning");
  });
});

describe("readFilters / writeFilters", () => {
  const q = "sort=price-desc&time=morning,night&minPrice=400&maxPrice=700&bus=vip&avail=1";
  const parsed: TripFilters = {
    windows: ["morning", "night"],
    minPrice: 400,
    maxPrice: 700,
    busTypes: ["vip"],
    availableOnly: true,
    sort: "price-desc",
  };

  it("readFilters reads the outbound keys", () => {
    expect(readFilters(new URLSearchParams(q), "out")).toEqual(parsed);
    expect(readFilters(new URLSearchParams(q), "ret")).toEqual(DEFAULT_FILTERS);
  });

  it("readFilters reads the r-prefixed keys", () => {
    const r = "rsort=price-desc&rtime=morning,night&rminPrice=400&rmaxPrice=700&rbus=vip&ravail=1";
    expect(readFilters(new URLSearchParams(r), "ret")).toEqual(parsed);
    expect(readFilters(new URLSearchParams(r), "out")).toEqual(DEFAULT_FILTERS);
  });

  it("readFilters drops unreadable values", () => {
    expect(readFilters(new URLSearchParams("time=foo,morning,morning"), "out").windows).toEqual([
      "morning",
    ]);
    expect(readFilters(new URLSearchParams("sort=xyz"), "out").sort).toBe("dep-asc");
    for (const v of ["-5", "abc", "12.5"]) {
      expect(readFilters(new URLSearchParams(`minPrice=${v}`), "out").minPrice).toBeNull();
    }
    expect(readFilters(new URLSearchParams("bus=coach,standard"), "out").busTypes).toEqual([
      "standard",
    ]);
    expect(readFilters(new URLSearchParams("avail=yes"), "out").availableOnly).toBe(false);
  });

  it("writeFilters round-trips and omits defaults", () => {
    for (const leg of ["out", "ret"] as const) {
      const written = writeFilters(new URLSearchParams("from=A&to=B"), leg, parsed);
      expect(readFilters(written, leg)).toEqual(parsed);
    }
    const base = "from=A&to=B&date=2026-12-16";
    const cleared = writeFilters(
      new URLSearchParams(`${base}&sort=price-asc`),
      "out",
      DEFAULT_FILTERS,
    );
    expect(cleared.toString()).toBe(base);
    const ret = writeFilters(
      new URLSearchParams(`${base}&sort=price-asc&time=night`),
      "ret",
      parsed,
    );
    expect(ret.get("sort")).toBe("price-asc");
    expect(ret.get("time")).toBe("night");
  });
});

describe("tripFacets / effectiveFilters", () => {
  const list = [
    trip({ id: "a", price: "450.00", departureAt: "2026-12-16T06:00:00+07:00" }),
    trip({ id: "b", price: "650.00", busType: "vip", departureAt: "2026-12-16T13:00:00+07:00" }),
    trip({ id: "c", price: "550.00", departureAt: "2026-12-16T22:00:00+07:00" }),
  ];

  it("tripFacets counts the whole list", () => {
    const facets = tripFacets(list);
    expect(facets.total).toBe(3);
    expect(facets.windows).toEqual({ morning: 1, afternoon: 1, evening: 0, night: 1 });
    expect(facets.busTypes).toEqual([
      { type: "standard", count: 2 },
      { type: "vip", count: 1 },
    ]);
    expect(facets.priceBounds).toEqual({ min: 450, max: 650 });
    expect(tripFacets([trip({ id: "x" }), trip({ id: "y" })]).priceBounds).toBeNull();
    const empty = tripFacets([]);
    expect(empty.total).toBe(0);
    expect(empty.priceBounds).toBeNull();
  });

  it("price bounds round outward", () => {
    expect(
      tripFacets([trip({ id: "a", price: "649.50" }), trip({ id: "b", price: "700.00" })])
        .priceBounds,
    ).toEqual({ min: 649, max: 700 });
    expect(
      tripFacets([trip({ id: "a", price: "450.00" }), trip({ id: "b", price: "650.01" })])
        .priceBounds,
    ).toEqual({ min: 450, max: 651 });
  });

  it("effectiveFilters swaps a reversed range", () => {
    const facets = tripFacets(list);
    const e = effectiveFilters(f({ minPrice: 600, maxPrice: 500 }), facets);
    expect([e.minPrice, e.maxPrice]).toEqual([500, 600]);
    expect(effectiveFilters(f({ minPrice: 100 }), facets).minPrice).toBeNull();
    expect(effectiveFilters(f({ maxPrice: 9999 }), facets).maxPrice).toBeNull();
    expect(effectiveFilters(f({ minPrice: 500 }), facets).minPrice).toBe(500);
    expect(effectiveFilters(f({ minPrice: 500 }), tripFacets([])).minPrice).toBeNull();
  });

  it("effectiveFilters drops absent bus types", () => {
    const vipOnly = tripFacets([
      trip({ id: "a", busType: "vip" }),
      trip({ id: "b", busType: "vip" }),
    ]);
    expect(effectiveFilters(f({ busTypes: ["standard"] }), vipOnly).busTypes).toEqual([]);
    expect(effectiveFilters(f({ busTypes: ["standard"] }), tripFacets(list)).busTypes).toEqual([
      "standard",
    ]);
  });
});

describe("applyFilters", () => {
  it("maxPrice compares in satang", () => {
    const l = [trip({ id: "a", price: "649.50" })];
    expect(applyFilters(l, f({ maxPrice: 649 }))).toEqual([]);
    expect(ids(applyFilters(l, f({ maxPrice: 650 })))).toEqual(["a"]);
  });

  it("applyFilters combines with AND", () => {
    const l = [
      trip({ id: "ok", departureAt: "2026-12-16T06:00:00+07:00", busType: "vip" }),
      trip({ id: "sold", departureAt: "2026-12-16T06:00:00+07:00", busType: "vip", seatsLeft: 0 }),
      trip({ id: "std", departureAt: "2026-12-16T06:00:00+07:00" }),
      trip({ id: "late", departureAt: "2026-12-16T13:00:00+07:00", busType: "vip" }),
    ];
    const busTypes: BusType[] = ["vip"];
    const out = applyFilters(l, f({ windows: ["morning"], busTypes, availableOnly: true }));
    expect(ids(out)).toEqual(["ok"]);
  });

  it("applyFilters sorts with stable ties", () => {
    const l = [
      trip({ id: "c", price: "500.00", departureAt: "2026-12-16T09:00:00+07:00" }),
      trip({ id: "b", price: "500.00", departureAt: "2026-12-16T08:00:00+07:00" }),
      trip({ id: "a", price: "500.00", departureAt: "2026-12-16T08:00:00+07:00" }),
      trip({ id: "d", price: "300.00", departureAt: "2026-12-16T10:00:00+07:00" }),
    ];
    const order = (sort: TripSort) => ids(applyFilters(l, f({ sort })));
    expect(order("dep-asc")).toEqual(["a", "b", "c", "d"]);
    expect(order("dep-desc")).toEqual(["d", "c", "a", "b"]);
    expect(order("price-asc")).toEqual(["d", "a", "b", "c"]);
    expect(order("price-desc")).toEqual(["a", "b", "c", "d"]);
  });
});

describe("activeFilterCount and clearFilters", () => {
  it("activeFilterCount and clearFilters", () => {
    const active = f({ windows: ["morning", "night"], availableOnly: true, sort: "price-asc" });
    expect(activeFilterCount(active)).toBe(2);
    expect(activeFilterCount(f({ sort: "dep-desc" }))).toBe(0);
    expect(activeFilterCount(f({ minPrice: 1, busTypes: ["vip"] }))).toBe(2);
    expect(clearFilters(active)).toEqual({ ...DEFAULT_FILTERS, sort: "price-asc" });
  });
});
