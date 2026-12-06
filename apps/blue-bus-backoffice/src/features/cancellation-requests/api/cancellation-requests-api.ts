import { api } from "@/service/api";
import type { ItemEnvelope, PageEnvelope } from "@/types/api";
import type {
  CancellationCount,
  CancellationQueueItem,
  CancellationQueuePage,
  CancellationReview,
  CancellationTab,
} from "../types";

export const QUEUE_PER_PAGE = 10;

const BASE = "/api/v1/admin/cancellation-requests";

function requestPath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

/** One page of the queue; `serverTime` comes from the page's items. */
export async function listCancellationRequests(
  tab: CancellationTab,
  page: number,
): Promise<CancellationQueuePage> {
  const res = await api.get<PageEnvelope<CancellationQueueItem>>(BASE, {
    params: { tab, page, perPage: QUEUE_PER_PAGE },
  });
  const { items, pagination } = res.data.data;
  return {
    items,
    nextPage: pagination.nextPage,
    serverTime: items[0]?.serverTime ?? null,
    receivedAt: Date.now(),
  };
}

export async function fetchCancellationCount(): Promise<CancellationCount> {
  const res = await api.get<ItemEnvelope<CancellationCount>>(`${BASE}/count`);
  return res.data.data.item;
}

export async function fetchCancellationReview(id: string): Promise<CancellationReview> {
  const res = await api.get<ItemEnvelope<CancellationReview>>(requestPath(id));
  return res.data.data.item;
}

export async function approveCancellationRequest(id: string): Promise<CancellationReview> {
  const res = await api.post<ItemEnvelope<CancellationReview>>(`${requestPath(id)}/approve`);
  return res.data.data.item;
}

export async function rejectCancellationRequest(
  id: string,
  note: string,
): Promise<CancellationReview> {
  const res = await api.post<ItemEnvelope<CancellationReview>>(`${requestPath(id)}/reject`, {
    note,
  });
  return res.data.data.item;
}
