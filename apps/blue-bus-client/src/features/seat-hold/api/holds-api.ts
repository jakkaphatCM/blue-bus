import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Hold } from "../types";

/** Holds `seatNos` on one trip, replacing the caller's previous hold. */
export async function createHold(tripId: string, seatNos: string[]): Promise<Hold> {
  const res = await api.post<ItemEnvelope<Hold>>("/api/v1/holds", {
    legs: [{ tripId, seatNos }],
  });
  return res.data.data.item;
}

/** The caller's live hold, or null when there is none. */
export async function fetchCurrentHold(): Promise<Hold | null> {
  const res = await api.get<ItemEnvelope<{ hold: Hold | null }>>("/api/v1/holds/current");
  return res.data.data.item.hold;
}

export async function releaseHold(id: string): Promise<void> {
  await api.delete(`/api/v1/holds/${encodeURIComponent(id)}`);
}
