import { api } from "@/service/api";

export async function releaseHold(id: string): Promise<void> {
  await api.delete(`/api/v1/holds/${encodeURIComponent(id)}`);
}
