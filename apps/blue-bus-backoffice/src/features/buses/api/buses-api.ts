import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type {
  BusDetail,
  BusImageUpload,
  BusInput,
  BusList,
  BusListQuery,
  BusPatch,
} from "../types";

const BASE = "/api/v1/admin/buses";

function busPath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

export async function listBuses(query: BusListQuery): Promise<BusList> {
  const params: Record<string, string> = { status: query.status };
  if (query.q) params.q = query.q;
  if (query.type) params.type = query.type;
  const res = await api.get<{ data: BusList }>(BASE, { params });
  const { items, counts } = res.data.data;
  return { items, counts };
}

export async function getBus(id: string): Promise<BusDetail> {
  const res = await api.get<ItemEnvelope<BusDetail>>(busPath(id));
  return res.data.data.item;
}

export async function createBus(input: BusInput): Promise<BusDetail> {
  const res = await api.post<ItemEnvelope<BusDetail>>(BASE, input);
  return res.data.data.item;
}

export async function updateBus(id: string, patch: BusPatch): Promise<BusDetail> {
  const res = await api.patch<ItemEnvelope<BusDetail>>(busPath(id), patch);
  return res.data.data.item;
}

export async function setBusActive(id: string, active: boolean): Promise<BusDetail> {
  const res = await api.post<ItemEnvelope<BusDetail>>(
    `${busPath(id)}/${active ? "activate" : "deactivate"}`,
  );
  return res.data.data.item;
}

/** Answers 204 with no body. */
export async function deleteBus(id: string): Promise<void> {
  await api.delete(busPath(id));
}

export async function presignBusImage(
  id: string,
  body: { contentType: string; size: number; replaceImageId?: string },
): Promise<BusImageUpload> {
  const res = await api.post<ItemEnvelope<BusImageUpload>>(`${busPath(id)}/images/uploads`, body);
  return res.data.data.item;
}

export async function attachBusImage(
  id: string,
  body: { uploadId: string; replaceImageId?: string },
): Promise<BusDetail> {
  const res = await api.post<ItemEnvelope<BusDetail>>(`${busPath(id)}/images`, body);
  return res.data.data.item;
}

export async function deleteBusImage(id: string, imageId: string): Promise<BusDetail> {
  const res = await api.delete<ItemEnvelope<BusDetail>>(
    `${busPath(id)}/images/${encodeURIComponent(imageId)}`,
  );
  return res.data.data.item;
}
