import { stationLabel, type StationRef } from "@/lib/station-label";
import type { AdminRoute, Schedule } from "../types";

export interface ProvinceGroup {
  province: string;
  routes: AdminRoute[];
  slotCount: number;
  /** Slots of this province with at least one gap. */
  warningCount: number;
}

const byThai = (a: ProvinceGroup, b: ProvinceGroup) => a.province.localeCompare(b.province, "th");

/** Routes grouped by origin province; provinces with a warning are pinned above the rest. */
export function groupByOriginProvince(
  routes: AdminRoute[],
  schedules: Schedule[],
): { pinned: ProvinceGroup[]; rest: ProvinceGroup[] } {
  const groups = new Map<string, ProvinceGroup>();
  const group = (province: string): ProvinceGroup => {
    let g = groups.get(province);
    if (!g) {
      g = { province, routes: [], slotCount: 0, warningCount: 0 };
      groups.set(province, g);
    }
    return g;
  };
  for (const route of routes) group(route.origin.province).routes.push(route);
  for (const slot of schedules) {
    const g = group(slot.route.origin.province);
    g.slotCount += 1;
    if (slot.gaps.length > 0) g.warningCount += 1;
  }
  const all = [...groups.values()];
  return {
    pinned: all.filter((g) => g.warningCount > 0).sort(byThai),
    rest: all.filter((g) => g.warningCount === 0).sort(byThai),
  };
}

/** Client-side province search; an empty query keeps everything. */
export function filterProvinces(groups: ProvinceGroup[], query: string): ProvinceGroup[] {
  const q = query.trim();
  if (q === "") return groups;
  return groups.filter((g) => g.province.includes(q));
}

/** The destination provinces of these routes, each once, in Thai order. */
export function destinationProvinces(routes: readonly AdminRoute[]): string[] {
  return [...new Set(routes.map((r) => r.destination.province))].sort((a, b) =>
    a.localeCompare(b, "th"),
  );
}

/** The routes ending in `to`; all of them without one. */
export function routesTo(routes: AdminRoute[], to: string | undefined): AdminRoute[] {
  return to ? routes.filter((r) => r.destination.province === to) : routes;
}

/**
 * A route under its origin province's heading: the province is already the
 * heading, so the origin is the station name only.
 */
export function routeTitleUnderProvince(
  route: { origin: StationRef; destination: StationRef },
  locale: "th" | "en" = "th",
): string {
  const { origin, destination } = route;
  const origName = locale === "en" && origin.nameEn ? origin.nameEn : origin.nameTh;
  return `${origName} → ${stationLabel(destination, locale)}`;
}
