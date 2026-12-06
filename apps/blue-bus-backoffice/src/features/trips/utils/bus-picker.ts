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

/** What a key does in the plate search box: Enter is swallowed, Escape closes only the list. */
export function searchKeyAction(key: string, composing = false): "none" | "swallow" | "close" {
  // Enter/Esc while a Thai IME composes belong to the IME.
  if (composing) return "none";
  if (key === "Enter") return "swallow";
  if (key === "Escape") return "close";
  return "none";
}

export type PickerEvent = { kind: "click"; detail: number } | { kind: "key"; key: string };

/**
 * Whether an event on a bus row's radio closes the picker. Arrow keys move
 * the radio selection while browsing (the browser fires a click with detail 0
 * and a change), so the list stays open; a pointer click (detail > 0, also
 * when forwarded from the row's label), Enter or Escape is the decision.
 */
export function closesPicker(event: PickerEvent): boolean {
  if (event.kind === "click") return event.detail > 0;
  return event.key === "Enter" || event.key === "Escape";
}
