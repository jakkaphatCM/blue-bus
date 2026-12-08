"use client";

import { useQueryClient } from "@tanstack/react-query";
import { parseApiError } from "@/lib/api-error";
import { seatMapKeys, useSeatMap } from "../api/use-seat-map";
import { DEGRADED_POLL_MS } from "../utils/stream-state";
import { useSeatStream } from "./use-seat-stream";

export function isTripNotFound(error: unknown): boolean {
  if (!error) return false;
  const { status, code } = parseApiError(error);
  return status === 404 || code === "TRIP_NOT_FOUND";
}

/**
 * The seat map kept live: the snapshot query plus the stream, polling every
 * 10 s while the stream is degraded (SSE-05). The stream stays closed for a
 * trip the snapshot reported missing, and while `enabled` is false (a round
 * trip's return that names the outbound itself).
 */
export function useLiveSeatMap(tripId: string, { enabled = true }: { enabled?: boolean } = {}) {
  const queryClient = useQueryClient();
  // Read from the cache (the query below re-renders this component when its
  // error arrives) because the stream hook must run before the query hook,
  // which needs the stream state for its poll interval.
  const missing = isTripNotFound(queryClient.getQueryState(seatMapKeys.detail(tripId))?.error);
  const stream = useSeatStream(tripId, { enabled: enabled && !missing });
  const query = useSeatMap(tripId, {
    pollMs: stream.state === "degraded" ? DEGRADED_POLL_MS : undefined,
  });
  return { query, streamState: stream.state, notFound: isTripNotFound(query.error) };
}
