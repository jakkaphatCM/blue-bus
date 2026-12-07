import type { BusType, BusUsage } from "../types";

export type UsageTypeFilter = "all" | BusType;

export interface UsageFilter {
  type: UsageTypeFilter;
  idleOnly: boolean;
  query: string;
}

export interface UsageSummary {
  total: number;
  /** Active buses with at least one active slot. */
  used: number;
  /** Active buses with no active slot (switched-off slots do not count). */
  idle: number;
  inactive: number;
}

/** An active bus that no active slot uses. */
export function isIdle(u: BusUsage): boolean {
  return u.bus.status === "active" && !u.slots.some((s) => s.active);
}

/** Buses with at least one active slot: the rest read "ยังไม่มีรอบ" in the picker. */
export function busesWithActiveSlots(
  schedules: readonly { active: boolean; bus: { id: string } }[],
): Set<string> {
  return new Set(schedules.filter((s) => s.active).map((s) => s.bus.id));
}

export function summarizeUsage(usages: BusUsage[]): UsageSummary {
  const inactive = usages.filter((u) => u.bus.status === "inactive").length;
  const idle = usages.filter(isIdle).length;
  return { total: usages.length, used: usages.length - inactive - idle, idle, inactive };
}

/** By plate, inactive buses last. */
export function sortUsage(usages: BusUsage[]): BusUsage[] {
  return [...usages].sort((a, b) => {
    const ai = a.bus.status === "inactive" ? 1 : 0;
    const bi = b.bus.status === "inactive" ? 1 : 0;
    return ai - bi || a.bus.plate.localeCompare(b.bus.plate, "th");
  });
}

function compact(value: string): string {
  return value.replace(/[\s-]/g, "").toLowerCase();
}

/** Type, "only buses without a slot" and plate search (spaces, hyphens, case ignored). */
export function filterUsage(usages: BusUsage[], f: UsageFilter): BusUsage[] {
  const q = compact(f.query);
  return usages
    .filter((u) => f.type === "all" || u.bus.type === f.type)
    .filter((u) => !f.idleOnly || isIdle(u))
    .filter((u) => q === "" || compact(u.bus.plate).includes(q));
}
