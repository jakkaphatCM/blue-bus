"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useReducer } from "react";
import { openEventStream } from "@/service/event-stream";
import { seatMapKeys } from "../api/use-seat-map";
import type { SeatMap } from "../types";
import { applySeatEvent } from "../utils/seat-events";
import { connectSeatStream } from "../utils/seat-stream-connection";
import { INITIAL_STREAM_STATUS, streamReducer, type StreamState } from "../utils/stream-state";

export interface UseSeatStreamOptions {
  /** False closes the stream (e.g. the trip does not exist). Default true. */
  enabled?: boolean;
}

/**
 * Live seat changes for one trip (SSE-01/02). `ready` and `resync` reload the
 * snapshot; `seat` events patch the cached map when newer. The stream closes
 * on unmount (SSE-04) and when disabled.
 */
export function useSeatStream(
  tripId: string,
  { enabled = true }: UseSeatStreamOptions = {},
): { state: StreamState } {
  const queryClient = useQueryClient();
  const [status, dispatch] = useReducer(streamReducer, INITIAL_STREAM_STATUS);

  useEffect(() => {
    if (!enabled) return;
    const key = seatMapKeys.detail(tripId);
    return connectSeatStream(
      () => openEventStream(`/api/v1/trips/${encodeURIComponent(tripId)}/seats/stream`),
      {
        onOpen: () => {
          dispatch("open");
        },
        onError: () => {
          dispatch("error");
        },
        onSnapshotNeeded: () => {
          void queryClient.invalidateQueries({ queryKey: key, exact: true });
        },
        onSeat: (e) => {
          const current = queryClient.getQueryData<SeatMap>(key);
          if (!current) return;
          const next = applySeatEvent(current, e);
          if (next !== current) queryClient.setQueryData(key, next);
        },
      },
    );
  }, [tripId, enabled, queryClient]);

  return { state: status.state };
}
