import type { BusLayout, BusSeat } from "../types";

/** The aisle is drawn after this 0-based seat column (both layouts seat two on the left). */
export const AISLE_AFTER_COL = 1;

export const MIN_ROWS = 1;
export const MAX_ROWS = 15;

const SEATS_PER_ROW: Record<BusLayout, number> = { "2-2": 4, "2-1": 3 };

/** Mirrors `seatlayout.Generate` in the API: row by row, `col` 0-based across seats, `1A`..`15D`. */
export function seatLayout(layout: BusLayout, rows: number): BusSeat[] {
  if (!Number.isInteger(rows) || rows < MIN_ROWS || rows > MAX_ROWS) {
    throw new RangeError("rows must be an integer from 1 to 15");
  }
  const per = SEATS_PER_ROW[layout];
  const seats: BusSeat[] = [];
  for (let row = 1; row <= rows; row++) {
    for (let col = 0; col < per; col++) {
      seats.push({ seatNo: String(row) + "ABCD".charAt(col), row, col });
    }
  }
  return seats;
}
