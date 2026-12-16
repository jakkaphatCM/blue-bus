import {
  compareShown,
  provinceLabels,
  provinceName,
  stationLabel,
  type StationRef,
} from "@/lib/station-label";
import type { AdminRoute, Schedule } from "../types";

export interface ProvinceGroup {
  /** The Thai province: the value in URLs and filters. */
  province: string;
  /** The province in the active locale. */
  label: string;
  routes: AdminRoute[];
  slotCount: number;
  /** Slots of this province with at least one gap. */
  warningCount: number;
}

const byLabel = (locale: "th" | "en") => (a: ProvinceGroup, b: ProvinceGroup) =>
  compareShown(a.label, b.label, locale);

/** Routes grouped by origin province; provinces with a warning are pinned above the rest. */
export function groupByOriginProvince(
  routes: AdminRoute[],
  schedules: Schedule[],
  locale: "th" | "en" = "th",
): { pinned: ProvinceGroup[]; rest: ProvinceGroup[] } {
  const groups = new Map<string, ProvinceGroup>();
  const group = (station: StationRef): ProvinceGroup => {
    const province = station.province;
    let g = groups.get(province);
    if (!g) {
      g = {
        province,
        label: provinceName(station, locale),
        routes: [],
        slotCount: 0,
        warningCount: 0,
      };
      groups.set(province, g);
    }
    return g;
  };
  for (const route of routes) group(route.origin).routes.push(route);
  for (const slot of schedules) {
    const g = group(slot.route.origin);
    g.slotCount += 1;
    if (slot.gaps.length > 0) g.warningCount += 1;
  }
  const all = [...groups.values()];
  return {
    pinned: all.filter((g) => g.warningCount > 0).sort(byLabel(locale)),
    rest: all.filter((g) => g.warningCount === 0).sort(byLabel(locale)),
  };
}

/** Client-side province search; an empty query keeps everything. */
export function filterProvinces(groups: ProvinceGroup[], query: string): ProvinceGroup[] {
  const q = query.trim();
  if (q === "") return groups;
  return groups.filter(
    (g) => g.province.includes(q) || g.label.toLowerCase().includes(q.toLowerCase()),
  );
}

/** The destination provinces (Thai values) of these routes, each once, in shown-name order. */
export function destinationProvinces(
  routes: readonly AdminRoute[],
  locale: "th" | "en" = "th",
): string[] {
  const labels = provinceLabels(
    routes.map((r) => r.destination),
    locale,
  );
  return [...labels.keys()].sort((a, b) =>
    compareShown(labels.get(a) ?? a, labels.get(b) ?? b, locale),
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
