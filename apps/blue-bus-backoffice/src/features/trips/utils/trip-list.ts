import type { DropdownOption } from "@/components/dropdown";
import type { Locale } from "@/lib/format-date";
import {
  compareShown,
  provinceLabels,
  provinceName,
  routeLabel,
  stationLabel,
  stationName,
} from "@/lib/station-label";
import type { AdminRoute, AdminTrip, TripStatus } from "../types";

const TRIP_STATUSES: readonly TripStatus[] = ["scheduled", "departed", "completed", "cancelled"];
const DATE = /^(\d{4})-(\d{2})-(\d{2})$/;

/** Rows per page when the URL says nothing, and the sizes the list offers. */
export const TRIPS_PER_PAGE = 20;
export const PER_PAGE_OPTIONS: readonly number[] = [10, 20, 50, 100];

/** The list's URL state: `?date=&province=&routeId=&status=&page=`. */
export interface TripListQuery {
  /** YYYY-MM-DD, Asia/Bangkok. */
  date: string;
  province?: string;
  routeId?: string;
  status?: TripStatus;
  /** From 2; page 1 is no `page` at all. */
  page?: number;
  /** One of PER_PAGE_OPTIONS other than 20 (the default is no `perPage`). */
  perPage?: number;
}

const bangkokDate = (d: Date) =>
  new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Bangkok",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(d);

/** `YYYY-MM-DD` of `now` in Asia/Bangkok, never the device zone. */
export function todayInBangkok(now: Date): string {
  return bangkokDate(now);
}

const DAY_MS = 24 * 3_600_000;

/**
 * Milliseconds from `now` to the next Asia/Bangkok midnight (always positive: exactly at
 * midnight it is a full day). Stepped on the Bangkok calendar, not as +24h from `now`.
 */
export function msUntilBangkokMidnight(now: Date): number {
  const [y, m, d] = bangkokDate(now).split("-").map(Number);
  const next = new Date(Date.UTC(y ?? 0, (m ?? 1) - 1, (d ?? 1) + 1));
  const midnight = Date.parse(`${next.toISOString().slice(0, 10)}T00:00:00+07:00`);
  return Math.min(midnight - now.getTime(), DAY_MS);
}

function isDate(value: string): boolean {
  const m = DATE.exec(value);
  if (!m) return false;
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
  return d.toISOString().slice(0, 10) === value;
}

/** The calendar day `days` after (or before) `date`. */
export function shiftDate(date: string, days: number): string {
  const m = DATE.exec(date);
  if (!m) return date;
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]) + days));
  return d.toISOString().slice(0, 10);
}

function clean(value: string | undefined): string | undefined {
  const v = value?.trim();
  return v === "" ? undefined : v;
}

/** The URL's raw values as a query: a bad date becomes today, unknown statuses and blanks are dropped. */
export function parseListQuery(
  raw: {
    date?: string;
    province?: string;
    routeId?: string;
    status?: string;
    page?: string;
    perPage?: string;
  },
  today: string,
): TripListQuery {
  const date = clean(raw.date);
  const status = TRIP_STATUSES.find((s) => s === raw.status);
  const province = clean(raw.province);
  const routeId = clean(raw.routeId);
  const page = parsePage(raw.page);
  const perPage = PER_PAGE_OPTIONS.find((n) => String(n) === raw.perPage);
  return {
    date: date !== undefined && isDate(date) ? date : today,
    ...(province ? { province } : {}),
    ...(routeId ? { routeId } : {}),
    ...(status ? { status } : {}),
    ...(page ? { page } : {}),
    ...(perPage && perPage !== TRIPS_PER_PAGE ? { perPage } : {}),
  };
}

/** A whole page number from 2 up (to the API's limit); page 1, blanks and junk are no page. */
function parsePage(value: string | undefined): number | undefined {
  if (value === undefined || !/^\d{1,7}$/.test(value)) return undefined;
  const n = Number(value);
  return n >= 2 && n <= 1_000_000 ? n : undefined;
}

/** A new filter or date starts again from the first page. */
export function changeFilters(query: TripListQuery, patch: Partial<TripListQuery>): TripListQuery {
  return { ...query, ...patch, page: undefined };
}

export function tripListHref(query: TripListQuery): string {
  const params = new URLSearchParams({ date: query.date });
  if (query.province) params.set("province", query.province);
  if (query.routeId) params.set("routeId", query.routeId);
  if (query.status) params.set("status", query.status);
  if (query.page && query.page > 1) params.set("page", String(query.page));
  if (query.perPage && query.perPage !== TRIPS_PER_PAGE)
    params.set("perPage", String(query.perPage));
  return `/admin/trips?${params.toString()}`;
}

/** The trip page, `/admin/trips/:tripId`. */
export function tripHref(id: string): string {
  return `/admin/trips/${encodeURIComponent(id)}`;
}

/** Origin provinces (Thai values) of the routes, once each, in shown-name order. */
export function originProvinces(routes: AdminRoute[], locale: Locale = "th"): string[] {
  const labels = provinceLabels(
    routes.map((r) => r.origin),
    locale,
  );
  return [...labels.keys()].sort((a, b) =>
    compareShown(labels.get(a) ?? a, labels.get(b) ?? b, locale),
  );
}

/** The routes the route filter offers: those starting in the province, or all without one. */
export function routesOfProvince(routes: AdminRoute[], province: string | undefined): AdminRoute[] {
  return province ? routes.filter((r) => r.origin.province === province) : routes;
}

/** Another origin province: a route that does not start there is cleared. */
export function changeProvince(
  query: TripListQuery,
  province: string | undefined,
  routes: AdminRoute[],
): TripListQuery {
  const rest: TripListQuery = {
    date: query.date,
    ...(query.status ? { status: query.status } : {}),
    ...(query.perPage ? { perPage: query.perPage } : {}),
  };
  const { routeId } = query;
  const keep = routeId && routesOfProvince(routes, province).some((r) => r.id === routeId);
  return { ...rest, ...(province ? { province } : {}), ...(keep ? { routeId } : {}) };
}

export type StatusChip = "scheduled" | "closed" | TripStatus;

/** "ปิดจอง" is a scheduled trip whose booking is closed; other statuses read as they are. */
export function statusChipOf(trip: Pick<AdminTrip, "status" | "bookingOpen">): StatusChip {
  return trip.status === "scheduled" && !trip.bookingOpen ? "closed" : trip.status;
}

/** Whether the trip arrives on a later Asia/Bangkok day than it departs ("+1 วัน"). */
export function arrivesNextDay(trip: Pick<AdminTrip, "departureAt" | "arrivalAt">): boolean {
  return bangkokDate(new Date(trip.arrivalAt)) > bangkokDate(new Date(trip.departureAt));
}

/** Noon of a `YYYY-MM-DD` Bangkok day as an instant, for the date formatters. */
export function dayInstant(date: string): string {
  return `${date}T12:00:00+07:00`;
}

/**
 * Route choices for a dropdown, grouped under their origin province (a stable
 * sort, so each province is one run): the row reads "หมอชิต 2 → ภูเก็ต (บขส. 2)"
 * under the heading "กรุงเทพมหานคร", the trigger shows the full route.
 * `mark` rewrites both for a route that cannot take a trip ("(ปิดใช้งาน)").
 */
export function routeOptions(
  routes: readonly AdminRoute[],
  locale: Locale,
  mark?: (text: string) => string,
): DropdownOption[] {
  return [...routes]
    .sort((a, b) =>
      compareShown(provinceName(a.origin, locale), provinceName(b.origin, locale), locale),
    )
    .map((r) => {
      const label = routeLabel(r.origin, r.destination, locale);
      const row = `${stationName(r.origin, locale)} → ${stationLabel(r.destination, locale)}`;
      const inactive = !r.usable && mark;
      return {
        value: r.id,
        label: inactive ? mark(label) : label,
        content: inactive ? mark(row) : row,
        group: provinceName(r.origin, locale),
      };
    });
}
