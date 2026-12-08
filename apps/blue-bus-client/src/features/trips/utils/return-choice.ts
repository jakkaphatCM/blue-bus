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
