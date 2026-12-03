import type { QueryClient } from "@tanstack/react-query";
import type { SeatEvent, SeatMap } from "../types";
import { applySeatEvent } from "../utils/seat-events";

/** The newest event per seat that one stream saw while the cache had no map yet. */
type Buffer = Map<string, SeatEvent>;

// Per query client and trip, one buffer per open stream: a stream only ever
// clears or drops its own, so two mounts of the same trip cannot erase each
// other's events.
const registry = new WeakMap<QueryClient, Map<string, Set<Buffer>>>();

function buffersFor(client: QueryClient, tripId: string): Set<Buffer> {
  let byTrip = registry.get(client);
  if (!byTrip) {
    byTrip = new Map();
    registry.set(client, byTrip);
  }
  let set = byTrip.get(tripId);
  if (!set) {
    set = new Set();
    byTrip.set(tripId, set);
  }
  return set;
}

export interface PendingSeatEvents {
  add: (e: SeatEvent) => void;
  clear: () => void;
  /** Clears and unregisters this stream's buffer. */
  close: () => void;
}

/** Opens a buffer for seat events that arrive before the first snapshot lands. */
export function openPendingSeatEvents(client: QueryClient, tripId: string): PendingSeatEvents {
  const buffer: Buffer = new Map();
  buffersFor(client, tripId).add(buffer);
  return {
    add: (e) => {
      const seen = buffer.get(e.seatNo);
      if (!seen || e.version > seen.version) buffer.set(e.seatNo, e);
    },
    clear: () => {
      buffer.clear();
    },
    close: () => {
      buffer.clear();
      const byTrip = registry.get(client);
      const set = byTrip?.get(tripId);
      set?.delete(buffer);
      if (set?.size === 0) byTrip?.delete(tripId);
    },
  };
}

/**
 * Applies every buffered event for the trip to a fetched snapshot. The version
 * guard in `applySeatEvent` drops events the snapshot already covers, so the
 * buffers can be applied to any number of snapshots.
 */
export function applyPendingSeatEvents(client: QueryClient, tripId: string, map: SeatMap): SeatMap {
  const set = registry.get(client)?.get(tripId);
  if (!set) return map;
  let out = map;
  for (const buffer of set) for (const e of buffer.values()) out = applySeatEvent(out, e);
  return out;
}
