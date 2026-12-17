import type { Manifest, ManifestRow } from "../types";

/** How a seat reads on the Staff seat view (MAN-02). */
export type SeatLook = "empty" | "notArrived" | "checkedIn";

export interface SeatInfo {
  seatNo: string;
  look: SeatLook;
  /** The seat's manifest rows: the active one first, then cancelled-later ones. */
  rows: ManifestRow[];
  /** Only cancelled-later rows (a boarding record): read as checked in. */
  cancelledLater: boolean;
}

/**
 * Judges every seat: no row is empty; an active (not cancelled) row decides
 * between not arrived and checked in; a seat with only cancelled-later rows
 * reads checked in. Keys are every layout seat plus any row's seat outside
 * the layout, so those rows still count.
 */
export function seatInfos(manifest: Pick<Manifest, "rows" | "layout">): Map<string, SeatInfo> {
  const bySeat = new Map<string, ManifestRow[]>();
  for (const seat of manifest.layout.seats) bySeat.set(seat.seatNo, []);
  for (const row of manifest.rows) {
    const rows = bySeat.get(row.seatNo);
    if (rows) rows.push(row);
    else bySeat.set(row.seatNo, [row]);
  }
  const out = new Map<string, SeatInfo>();
  for (const [seatNo, rows] of bySeat) {
    const active = rows.filter((r) => !r.bookingCancelled);
    const ordered = [...active, ...rows.filter((r) => r.bookingCancelled)];
    let look: SeatLook = "empty";
    if (active.length > 0) look = active.every((r) => r.checkIn) ? "checkedIn" : "notArrived";
    else if (rows.length > 0) look = "checkedIn";
    out.set(seatNo, {
      seatNo,
      look,
      rows: ordered,
      cancelledLater: active.length === 0 && rows.length > 0,
    });
  }
  return out;
}

/** Seats by look. A seat outside the layout counts only when it has a passenger. */
export function seatCounts(infos: Map<string, SeatInfo>): {
  arrived: number;
  notArrived: number;
  empty: number;
} {
  const counts = { arrived: 0, notArrived: 0, empty: 0 };
  for (const info of infos.values()) {
    if (info.look === "checkedIn") counts.arrived++;
    else if (info.look === "notArrived") counts.notArrived++;
    else counts.empty++;
  }
  return counts;
}
