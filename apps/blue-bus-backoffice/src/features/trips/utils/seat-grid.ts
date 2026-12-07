import type { AdminSeat, AdminSeatMap } from "../types";

export interface SeatRow {
  no: number;
  /** Seats left of the aisle; null where the layout has no seat. */
  left: (AdminSeat | null)[];
  right: (AdminSeat | null)[];
}

/** The map as drawn: rows front to back, each split at the aisle. */
export function seatRows(map: AdminSeatMap): SeatRow[] {
  const cols = map.seats.reduce((max, s) => Math.max(max, s.col + 1), 0);
  const at = new Map(map.seats.map((s) => [`${String(s.row)}:${String(s.col)}`, s]));
  const rows: SeatRow[] = [];
  for (let r = 1; r <= map.rows; r++) {
    const row: SeatRow = { no: r, left: [], right: [] };
    for (let c = 0; c < cols; c++) {
      (c <= map.aisleAfterCol ? row.left : row.right).push(
        at.get(`${String(r)}:${String(c)}`) ?? null,
      );
    }
    rows.push(row);
  }
  return rows;
}
