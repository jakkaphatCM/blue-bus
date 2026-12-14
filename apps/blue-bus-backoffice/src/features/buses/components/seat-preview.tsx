"use client";

import { useTranslations } from "next-intl";
import { Fragment } from "react";
import { cn } from "@/lib/utils";
import type { BusLayout, BusSeat } from "../types";
import { AISLE_AFTER_COL } from "../utils/seat-layout";

export interface SeatPreviewProps {
  /** The bus's seats (`seatLayout` for a draft, the detail's `seats` for a saved bus). */
  seats: readonly BusSeat[];
  layout: BusLayout;
  /** `sm` in the form dialogs' side panel, `md` on the bus page. */
  size?: "sm" | "md";
}

const SEAT: Record<"sm" | "md", string> = {
  sm: "h-6 w-7 text-[10px]",
  md: "h-7.5 w-8.5 text-[11px]",
};

function byRow(seats: readonly BusSeat[]): BusSeat[][] {
  const rows = new Map<number, BusSeat[]>();
  for (const seat of seats) {
    const row = rows.get(seat.row);
    if (row) row.push(seat);
    else rows.set(seat.row, [seat]);
  }
  return [...rows.entries()]
    .sort(([a], [b]) => a - b)
    .map(([, row]) => [...row].sort((a, b) => a.col - b.col));
}

/**
 * A plan of the bus seen from above: "หน้ารถ" on top, then one line per row with
 * the aisle after the second seat. A picture to screen readers, named by its layout.
 */
export function SeatPreview({ seats, layout, size = "md" }: SeatPreviewProps) {
  const t = useTranslations("buses.preview");
  const rows = byRow(seats);
  return (
    <div
      role="img"
      aria-label={t("label", { layout, rows: rows.length })}
      data-testid="seat-preview"
      className="flex flex-col gap-1.5 self-center rounded-t-[22px] rounded-b-[10px] border-2 border-divider bg-surface px-3 pt-3 pb-3.5"
    >
      <div className="mb-0.5 border-b border-dashed border-divider pb-1.5 text-center text-[11px] text-faint">
        {t("front")}
      </div>
      {rows.map((row, i) => (
        <div
          key={row[0]?.row ?? i}
          data-testid="seat-preview-row"
          className="flex items-center gap-1.5"
        >
          {row.map((seat) => (
            <Fragment key={seat.seatNo}>
              <div
                data-testid="seat-preview-seat"
                className={cn(
                  "flex items-center justify-center rounded-t-[7px] rounded-b-[4px] border border-[#93aeea] bg-brand-subtle font-semibold text-brand-hover tabular-nums",
                  SEAT[size],
                )}
              >
                {seat.seatNo}
              </div>
              {seat.col === AISLE_AFTER_COL ? (
                <div
                  data-testid="seat-preview-aisle"
                  className="w-4.5 text-center text-[10px] text-disabled"
                >
                  {i === 0 ? t("aisle") : null}
                </div>
              ) : null}
            </Fragment>
          ))}
        </div>
      ))}
    </div>
  );
}
