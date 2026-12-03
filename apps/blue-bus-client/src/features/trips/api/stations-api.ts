import { api } from "@/service/api";
import type { ItemsEnvelope } from "@/types/api";
import type { Station } from "@/types/trip";

/** Public catalogue call: no session token is needed or sent. */
export async function fetchStations(): Promise<Station[]> {
  const res = await api.get<ItemsEnvelope<Station>>("/api/v1/stations", { skipAuth: true });
  return res.data.data.items;
}
