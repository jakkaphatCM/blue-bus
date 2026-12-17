import { Fragment, type ReactNode } from "react";
import { cn } from "@/lib/utils";

/** A seat's place in the bus: `row` 1-based front to back, `col` 0-based. */
export interface GridSeat {
  seatNo: string;
  row: number;
  col: number;
}

/** A bus seat layout: `aisleAfterCol` is the 0-based column after which the aisle runs. */
export interface GridLayout<S extends GridSeat> {
  rows: number;
  aisleAfterCol: number;
  seats: S[];
}

export interface SeatRow<S extends GridSeat> {
  no: number;
  /** Seats left of the aisle; null where the layout has no seat. */
  left: (S | null)[];
  right: (S | null)[];
}

/** The map as drawn: rows front to back, each split at the aisle. */
export function seatRows<S extends GridSeat>(layout: GridLayout<S>): SeatRow<S>[] {
  const cols = layout.seats.reduce((max, s) => Math.max(max, s.col + 1), 0);
  const at = new Map(layout.seats.map((s) => [`${String(s.row)}:${String(s.col)}`, s]));
  const rows: SeatRow<S>[] = [];
  for (let r = 1; r <= layout.rows; r++) {
    const row: SeatRow<S> = { no: r, left: [], right: [] };
    for (let c = 0; c < cols; c++) {
      (c <= layout.aisleAfterCol ? row.left : row.right).push(
        at.get(`${String(r)}:${String(c)}`) ?? null,
      );
    }
    rows.push(row);
  }
  return rows;
}

/** Cell size per grid size; `compact` fits a 2-2 bus in a 360px phone. */
const CELL: Record<"regular" | "compact", string> = {
  regular: "h-11 w-12 md:h-10 md:w-11",
  compact: "h-10 w-11",
};

export interface SeatGridProps<S extends GridSeat> {
  layout: GridLayout<S>;
  /** Draws one seat; `cellClass` sizes it like every other cell. */
  renderSeat: (seat: S, cellClass: string) => ReactNode;
  frontLabel: string;
  /** Accessible name of the map. */
  label: string;
  size?: "regular" | "compact";
  testId?: string;
}

/**
 * The bus from the front: a windscreen curve with `frontLabel`, then each
 * row numbered, split at the aisle. A position with no seat is an empty
 * spacer of the cell size. Shared by the Admin seat page and the Staff
 * seat view.
 */
export function SeatGrid<S extends GridSeat>({
  layout,
  renderSeat,
  frontLabel,
  label,
  size = "regular",
  testId = "seat-map",
}: SeatGridProps<S>) {
  const cellClass = CELL[size];
  const gap = size === "compact" ? "gap-1" : "gap-1.5";
  const cell = (seat: S | null, key: string) =>
    seat ? (
      <Fragment key={seat.seatNo}>{renderSeat(seat, cellClass)}</Fragment>
    ) : (
      <span key={key} aria-hidden="true" className={cellClass} />
    );

  return (
    <div
      role="group"
      aria-label={label}
      data-testid={testId}
      className={cn("inline-grid self-center", gap)}
    >
      <div className="flex flex-col items-center gap-1 pb-1">
        <div className="h-6 w-0 min-w-full">
          <svg
            viewBox="0 0 300 34"
            preserveAspectRatio="none"
            aria-hidden="true"
            className="block h-full w-full text-ink"
          >
            <path
              d="M2 32 Q150 -10 298 32"
              fill="none"
              stroke="currentColor"
              strokeWidth="4"
              strokeLinecap="round"
              vectorEffect="non-scaling-stroke"
            />
          </svg>
        </div>
        <span data-testid="seat-map-front" className="text-xs font-semibold text-ink">
          {frontLabel}
        </span>
      </div>
      {seatRows(layout).map((row) => (
        <div key={row.no} className={cn("flex items-center", gap)}>
          <span aria-hidden="true" className="w-5 text-right text-xs text-disabled">
            {row.no}
          </span>
          {row.left.map((s, i) => cell(s, `${String(row.no)}-l${String(i)}`))}
          <span aria-hidden="true" data-testid="seat-aisle" className="w-5" />
          {row.right.map((s, i) => cell(s, `${String(row.no)}-r${String(i)}`))}
        </div>
      ))}
    </div>
  );
}
