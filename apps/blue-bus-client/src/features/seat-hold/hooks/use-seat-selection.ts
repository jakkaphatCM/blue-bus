"use client";

import { useCallback, useState } from "react";
import type { Seat, SeatMap } from "../types";
import {
  EMPTY_SELECTION,
  MAX_SEATS_PER_BOOKING,
  preselect,
  reconcile,
  startingSeats,
  toggleSeat,
  type Selection,
} from "../utils/selection";

export interface UseSeatSelectionArgs {
  map: SeatMap | undefined;
  /** `?seats=` from the url, applied once when the first map arrives. */
  initialSeats: string[];
  /** The user's own held seats on this trip; selectable like free ones (H24). */
  own: ReadonlySet<string>;
  /**
   * The most seats this leg may take: the per-booking cap, or a round trip's
   * return capped at the outbound count. Applies to new picks and to the
   * preselection; seats already picked are not dropped when it shrinks.
   */
  max?: number;
}

/**
 * The visitor's picked seats, kept in step with the live map: seats that get
 * taken are dropped and reported in `lost` until the next pick (SSE-03); a
 * map that is no longer bookable clears the selection. `fullTaps` counts taps
 * refused because the cap was reached, so the page can answer each one.
 */
export function useSeatSelection({
  map,
  initialSeats,
  own,
  max = MAX_SEATS_PER_BOOKING,
}: UseSeatSelectionArgs) {
  const [selection, setSelection] = useState<Selection>(EMPTY_SELECTION);
  const [lost, setLost] = useState<string[]>([]);
  const [fullTaps, setFullTaps] = useState(0);
  const [synced, setSynced] = useState<{ map: SeatMap; own: ReadonlySet<string> } | null>(null);

  // Adjust state while rendering when the map (or own) changes, so a taken
  // seat never renders as selected for a frame.
  if (map && (synced?.map !== map || synced.own !== own)) {
    setSynced({ map, own });
    if (!map.bookable) {
      if (selection.seatNos.length > 0) setSelection(EMPTY_SELECTION);
      if (lost.length > 0) setLost([]);
    } else if (synced === null) {
      setSelection(preselect(startingSeats(initialSeats, own), map, own, max));
    } else if (
      synced.own.size === 0 &&
      own.size > 0 &&
      selection.seatNos.length === 0 &&
      initialSeats.length === 0
    ) {
      // The user's hold arrived after the first map: preselect its seats.
      setSelection(preselect([...own], map, own, max));
    } else {
      const r = reconcile(selection, map, own);
      if (r.lost.length > 0) {
        setSelection(r.selection);
        setLost([...lost.filter((n) => !r.lost.includes(n)), ...r.lost]);
      }
    }
  }

  /** Picks or drops the seat; returns the selection it leaves. */
  const toggle = useCallback(
    (seat: Seat): Selection => {
      if (!map?.bookable) return selection;
      const r = toggleSeat(selection, seat, own, max);
      if (r.rejected === "full") setFullTaps((n) => n + 1);
      if (r.selection !== selection) {
        setSelection(r.selection);
        setLost([]);
      }
      return r.selection;
    },
    [map, selection, own, max],
  );

  /** Drops every pick and notice (e.g. the seats were taken at hold time). */
  const clear = useCallback(() => {
    setSelection(EMPTY_SELECTION);
    setLost([]);
  }, []);

  /**
   * Removes these seats from the pick without naming them in `lost` (a
   * round-trip hold failed on them; the page names them itself).
   */
  const drop = useCallback((seatNos: string[]) => {
    setSelection((sel) => {
      const kept = sel.seatNos.filter((n) => !seatNos.includes(n));
      return kept.length === sel.seatNos.length ? sel : { seatNos: kept };
    });
  }, []);

  return {
    selection,
    lost,
    fullTaps,
    /** The first map has been applied (the preselection is in `selection`). */
    synced: synced !== null,
    toggle,
    clear,
    drop,
  };
}
