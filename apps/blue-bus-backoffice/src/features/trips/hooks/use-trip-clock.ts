"use client";

import { useEffect, useRef, useState } from "react";
import type { TripOpsView } from "../types";
import { nextTripBoundary } from "../utils/trip-ops";

/** Fire just past a boundary, so the server (same clock, give or take) already sees it. */
const GRACE_MS = 1_000;
/** setTimeout overflows past ~24.8 days; a far trip re-arms daily instead. */
const MAX_DELAY_MS = 24 * 3_600_000;

/**
 * The "now" time-based trip UI renders with: `since` (when the server judged
 * the trips, e.g. the query's `dataUpdatedAt`) until the next boundary of
 * `nextTripBoundary` passes. One timer at a time, armed for that boundary: it
 * moves `now` on and, where the server's rules change (depart window, cutoff,
 * departure), calls `onBoundary` to refetch. No polling in between.
 */
export function useTripClock(
  trips: readonly Pick<TripOpsView, "status" | "departureAt">[],
  since: number,
  onBoundary: () => void,
): number {
  const [tick, setTick] = useState(0);
  const now = Math.max(since, tick);
  const next = nextTripBoundary(trips, now);
  const at = next?.at;
  const refetch = next?.refetch ?? false;

  const callback = useRef(onBoundary);
  useEffect(() => {
    callback.current = onBoundary;
  }, [onBoundary]);

  useEffect(() => {
    if (at === undefined) return;
    const delay = Math.min(Math.max(0, at - Date.now()) + GRACE_MS, MAX_DELAY_MS);
    const id = setTimeout(() => {
      const fired = Date.now();
      // A capped wait wakes early: move `now` on and re-arm for the same boundary.
      setTick(fired);
      if (refetch && fired >= at) callback.current();
    }, delay);
    return () => {
      clearTimeout(id);
    };
  }, [at, refetch, now]);

  return now;
}
