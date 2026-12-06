import type { AdminBus, BusType } from "../types";

export type BusTypeFilter = "all" | BusType;

/** The bus's clashes with the probe: slot mode or trip mode, empty without a probe. */
export function busConflictCount(bus: AdminBus): number {
  return (bus.slotConflicts?.length ?? 0) + (bus.tripConflicts?.length ?? 0);
}

function compact(value: string): string {
  return value.replace(/[\s-]/g, "").toLowerCase();
}

/**
 * What the bus picker lists: active buses of the type whose plate matches the
 * query (spaces, hyphens and case ignored), free ones first (the slot's
 * current bus leading, then by plate), busy ones apart by plate.
 */
export function pickerBuses(
  buses: AdminBus[],
  { type, query, currentBusId }: { type: BusTypeFilter; query: string; currentBusId?: string },
): { free: AdminBus[]; busy: AdminBus[] } {
  const q = compact(query);
  const shown = buses
    .filter((b) => b.status === "active")
    .filter((b) => type === "all" || b.type === type)
    .filter((b) => q === "" || compact(b.plate).includes(q))
    .sort((a, b) => a.plate.localeCompare(b.plate, "th"));
  const free = shown.filter((b) => busConflictCount(b) === 0);
  const busy = shown.filter((b) => busConflictCount(b) > 0);
  const current = free.findIndex((b) => b.id === currentBusId);
  if (current > 0) free.unshift(...free.splice(current, 1));
  return { free, busy };
}
