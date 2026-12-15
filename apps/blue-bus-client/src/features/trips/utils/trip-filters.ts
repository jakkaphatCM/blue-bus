import { bangkokHour } from "@/lib/bangkok-time";
import { toSatang } from "@/lib/money";
import type { BusType, TripSummary } from "@/types/trip";

export type TimeWindow = "morning" | "afternoon" | "evening" | "night";
export const TIME_WINDOWS: readonly TimeWindow[] = ["morning", "afternoon", "evening", "night"];

export type TripSort = "dep-asc" | "dep-desc" | "price-asc" | "price-desc";
export const TRIP_SORTS: readonly TripSort[] = ["dep-asc", "dep-desc", "price-asc", "price-desc"];

export type FilterLeg = "out" | "ret";

const BUS_TYPES: readonly BusType[] = ["standard", "vip"];

/** Prices are whole baht. */
export interface TripFilters {
  windows: TimeWindow[];
  minPrice: number | null;
  maxPrice: number | null;
  busTypes: BusType[];
  availableOnly: boolean;
  sort: TripSort;
}

export const DEFAULT_FILTERS: TripFilters = {
  windows: [],
  minPrice: null,
  maxPrice: null,
  busTypes: [],
  availableOnly: false,
  sort: "dep-asc",
};

interface Keys {
  sort: string;
  time: string;
  minPrice: string;
  maxPrice: string;
  bus: string;
  avail: string;
}

const KEYS: Record<FilterLeg, Keys> = {
  out: {
    sort: "sort",
    time: "time",
    minPrice: "minPrice",
    maxPrice: "maxPrice",
    bus: "bus",
    avail: "avail",
  },
  ret: {
    sort: "rsort",
    time: "rtime",
    minPrice: "rminPrice",
    maxPrice: "rmaxPrice",
    bus: "rbus",
    avail: "ravail",
  },
};

function readList<T extends string>(raw: string | null, known: readonly T[]): T[] {
  if (!raw) return [];
  const present = new Set(raw.split(","));
  return known.filter((k) => present.has(k));
}

function readBaht(raw: string | null): number | null {
  if (raw === null || !/^\d+$/.test(raw)) return null;
  const n = Number(raw);
  return Number.isSafeInteger(n) ? n : null;
}

export function readFilters(params: URLSearchParams, leg: FilterLeg): TripFilters {
  const k = KEYS[leg];
  const sort = params.get(k.sort);
  return {
    windows: readList(params.get(k.time), TIME_WINDOWS),
    minPrice: readBaht(params.get(k.minPrice)),
    maxPrice: readBaht(params.get(k.maxPrice)),
    busTypes: readList(params.get(k.bus), BUS_TYPES),
    availableOnly: params.get(k.avail) === "1",
    sort: TRIP_SORTS.find((s) => s === sort) ?? DEFAULT_FILTERS.sort,
  };
}

/** A copy of `params` with this leg's filter keys replaced; defaults are omitted. */
export function writeFilters(
  params: URLSearchParams,
  leg: FilterLeg,
  filters: TripFilters,
): URLSearchParams {
  const k = KEYS[leg];
  const next = new URLSearchParams(params);
  for (const key of [k.sort, k.time, k.minPrice, k.maxPrice, k.bus, k.avail]) next.delete(key);
  if (filters.sort !== DEFAULT_FILTERS.sort) next.set(k.sort, filters.sort);
  if (filters.windows.length > 0) next.set(k.time, filters.windows.join(","));
  if (filters.minPrice !== null) next.set(k.minPrice, String(filters.minPrice));
  if (filters.maxPrice !== null) next.set(k.maxPrice, String(filters.maxPrice));
  if (filters.busTypes.length > 0) next.set(k.bus, filters.busTypes.join(","));
  if (filters.availableOnly) next.set(k.avail, "1");
  return next;
}

export function timeWindowOf(departureAt: string): TimeWindow {
  const hour = bangkokHour(departureAt);
  if (hour >= 5 && hour < 12) return "morning";
  if (hour >= 12 && hour < 17) return "afternoon";
  if (hour >= 17 && hour < 21) return "evening";
  return "night";
}

export interface TripFacets {
  total: number;
  windows: Record<TimeWindow, number>;
  busTypes: { type: BusType; count: number }[];
  priceBounds: { min: number; max: number } | null;
}

export function tripFacets(trips: TripSummary[]): TripFacets {
  const windows: Record<TimeWindow, number> = { morning: 0, afternoon: 0, evening: 0, night: 0 };
  const types: Record<BusType, number> = { standard: 0, vip: 0 };
  let min = Infinity;
  let max = -Infinity;
  for (const t of trips) {
    windows[timeWindowOf(t.departureAt)] += 1;
    types[t.busType] += 1;
    const satang = toSatang(t.price);
    min = Math.min(min, satang);
    max = Math.max(max, satang);
  }
  const lo = Math.floor(min / 100);
  const hi = Math.ceil(max / 100);
  return {
    total: trips.length,
    windows,
    busTypes: BUS_TYPES.filter((type) => types[type] > 0).map((type) => ({
      type,
      count: types[type],
    })),
    priceBounds: trips.length > 0 && lo < hi ? { min: lo, max: hi } : null,
  };
}

export function effectiveFilters(filters: TripFilters, facets: TripFacets): TripFilters {
  const present = facets.busTypes.map((b) => b.type);
  const busTypes = present.length < 2 ? [] : filters.busTypes.filter((t) => present.includes(t));

  let minPrice: number | null = null;
  let maxPrice: number | null = null;
  const bounds = facets.priceBounds;
  if (bounds) {
    let lo = filters.minPrice;
    let hi = filters.maxPrice;
    if (lo !== null && hi !== null && lo > hi) [lo, hi] = [hi, lo];
    const clamp = (n: number) => Math.min(Math.max(n, bounds.min), bounds.max);
    if (lo !== null) lo = clamp(lo);
    if (hi !== null) hi = clamp(hi);
    minPrice = lo === bounds.min ? null : lo;
    maxPrice = hi === bounds.max ? null : hi;
  }
  return { ...filters, busTypes, minPrice, maxPrice };
}

export function applyFilters(trips: TripSummary[], filters: TripFilters): TripSummary[] {
  const kept = trips.filter((t) => {
    if (filters.windows.length > 0 && !filters.windows.includes(timeWindowOf(t.departureAt)))
      return false;
    const satang = toSatang(t.price);
    if (filters.minPrice !== null && satang < filters.minPrice * 100) return false;
    if (filters.maxPrice !== null && satang > filters.maxPrice * 100) return false;
    if (filters.busTypes.length > 0 && !filters.busTypes.includes(t.busType)) return false;
    if (filters.availableOnly && t.seatsLeft <= 0) return false;
    return true;
  });
  const dep = (t: TripSummary) => new Date(t.departureAt).getTime();
  const byDeparture = (a: TripSummary, b: TripSummary) => dep(a) - dep(b);
  const byPrice = (a: TripSummary, b: TripSummary) => toSatang(a.price) - toSatang(b.price);
  const byId = (a: TripSummary, b: TripSummary) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0);
  const primary: Record<TripSort, (a: TripSummary, b: TripSummary) => number> = {
    "dep-asc": byDeparture,
    "dep-desc": (a, b) => byDeparture(b, a),
    "price-asc": byPrice,
    "price-desc": (a, b) => byPrice(b, a),
  };
  return kept.sort((a, b) => primary[filters.sort](a, b) || byDeparture(a, b) || byId(a, b));
}

export function activeFilterCount(filters: TripFilters): number {
  return [
    filters.windows.length > 0,
    filters.minPrice !== null || filters.maxPrice !== null,
    filters.busTypes.length > 0,
    filters.availableOnly,
  ].filter(Boolean).length;
}

export function clearFilters(filters: TripFilters): TripFilters {
  return { ...DEFAULT_FILTERS, sort: filters.sort };
}
