import type { TripSummary } from "@/types/trip";
import { legsInOrder } from "./legs-in-order";

export type ReturnCardState = "selectable" | "full" | "beforeArrival";

/** A card that leaves before the outbound arrives reads so even when full (it can never be chosen). */
export function returnCardState(out: TripSummary, ret: TripSummary): ReturnCardState {
  if (!legsInOrder(out, ret)) return "beforeArrival";
  return ret.seatsLeft > 0 ? "selectable" : "full";
}

export function hasSelectableReturn(out: TripSummary, rets: TripSummary[]): boolean {
  return rets.some((ret) => returnCardState(out, ret) === "selectable");
}

/**
 * The chosen return card, only while it can still be chosen: one that turned
 * full (or is no longer listed) after the click is not the selection.
 */
export function selectedReturn(
  out: TripSummary,
  rets: TripSummary[],
  selectedId: string | null,
): TripSummary | null {
  const ret = rets.find((trip) => trip.id === selectedId);
  return ret && returnCardState(out, ret) === "selectable" ? ret : null;
}
