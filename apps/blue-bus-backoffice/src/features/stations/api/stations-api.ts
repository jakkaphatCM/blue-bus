import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type {
  AdminStation,
  CatalogueCounts,
  CatalogueQuery,
  CreateStationInput,
  StationDetail,
  StationList,
  UpdateStationInput,
} from "../types";

const BASE = "/api/v1/admin/stations";

interface ListEnvelope {
  data: { items: AdminStation[]; counts: CatalogueCounts };
}

function stationPath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

export async function listStations(query: CatalogueQuery): Promise<StationList> {
  const params = query.q ? { status: query.status, q: query.q } : { status: query.status };
  const res = await api.get<ListEnvelope>(BASE, { params });
  const { items, counts } = res.data.data;
  return { items, counts };
}

export async function fetchStation(id: string): Promise<StationDetail> {
  const res = await api.get<ItemEnvelope<StationDetail>>(stationPath(id));
  return res.data.data.item;
}

export async function createStation(input: CreateStationInput): Promise<StationDetail> {
  const res = await api.post<ItemEnvelope<StationDetail>>(BASE, input);
  return res.data.data.item;
}

export async function updateStation(id: string, input: UpdateStationInput): Promise<StationDetail> {
  const res = await api.patch<ItemEnvelope<StationDetail>>(stationPath(id), input);
  return res.data.data.item;
}

export async function deactivateStation(id: string): Promise<StationDetail> {
  const res = await api.post<ItemEnvelope<StationDetail>>(`${stationPath(id)}/deactivate`);
  return res.data.data.item;
}

export async function activateStation(id: string): Promise<StationDetail> {
  const res = await api.post<ItemEnvelope<StationDetail>>(`${stationPath(id)}/activate`);
  return res.data.data.item;
}

export function setStationActive(id: string, active: boolean): Promise<StationDetail> {
  return active ? activateStation(id) : deactivateStation(id);
}

export async function deleteStation(id: string): Promise<void> {
  await api.delete(stationPath(id));
}
