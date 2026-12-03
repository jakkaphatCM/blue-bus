"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useReducer } from "react";
import { openEventStream } from "@/service/event-stream";
import { createSeatCacheSync } from "../api/seat-cache-sync";
import { connectSeatStream } from "../utils/seat-stream-connection";
import { INITIAL_STREAM_STATUS, streamReducer, type StreamState } from "../utils/stream-state";

export interface UseSeatStreamOptions {
  /** False closes the stream (e.g. the trip does not exist). Default true. */
  enabled?: boolean;
}

/**
 * Live seat changes for one trip (SSE-01/02). `ready` and `resync` reload the
 * snapshot (even while the first one is still loading); `seat` events patch
 * the cached map when newer, or wait for the first map. The stream closes on
 * unmount (SSE-04) and when disabled.
 */
export function useSeatStream(
  tripId: string,
  { enabled = true }: UseSeatStreamOptions = {},
): { state: StreamState } {
  const queryClient = useQueryClient();
  const [status, dispatch] = useReducer(streamReducer, INITIAL_STREAM_STATUS);

  useEffect(() => {
    if (!enabled) return;
    const sync = createSeatCacheSync(queryClient, tripId);
    const disconnect = connectSeatStream(
      () => openEventStream(`/api/v1/trips/${encodeURIComponent(tripId)}/seats/stream`),
      {
        onOpen: () => {
          dispatch("open");
        },
        onError: () => {
          dispatch("error");
        },
        onSnapshotNeeded: () => {
          void sync.reloadSnapshot();
        },
        onSeat: sync.applyEvent,
      },
    );
    return () => {
      disconnect();
      sync.dispose();
    };
  }, [tripId, enabled, queryClient]);

  return { state: status.state };
}
