"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { Seat, SeatMap as SeatMapData } from "../types";
import { isLimitBlocked } from "../utils/selection";
import { seatRows } from "../utils/seat-grid";
import { SEAT_SWATCH, SEAT_TEXT, seatLook } from "./seat-look";

const SEAT_SIZE = "h-11 w-13 lg:h-13 lg:w-15";

export interface SeatMapProps {
  map: SeatMapData;
  /** Picked seat numbers. */
  selected: readonly string[];
  own: ReadonlySet<string>;
  /** The seat cap shown as limit-blocked seats (a round trip's return: the outbound count). */
  max?: number;
  onToggle: (seat: Seat) => void;
}

/**
 * The bus drawn front to back: the windscreen arc, then each row split at
 * the aisle. Every seat is a toggle button (52×44 on mobile, 60×52 from lg).
 */
export function SeatMap({ map, selected, own, max, onToggle }: SeatMapProps) {
  const t = useTranslations("seats");
  const tType = useTranslations("common.busType");

  const cell = (seat: Seat | null, key: string) => {
    if (!seat) return <span key={key} aria-hidden="true" className={SEAT_SIZE} />;
    const isSelected = selected.includes(seat.seatNo);
    const look = seatLook(seat, isSelected, own, map.bookable);
    const limited = isLimitBlocked({ seatNos: [...selected] }, seat, own, max) && map.bookable;
    const dataStatus = isSelected ? "selected" : own.has(seat.seatNo) ? "available" : seat.status;
    return (
      <button
        key={key}
        type="button"
        data-testid={`seat-${seat.seatNo}`}
        data-status={dataStatus}
        aria-label={t("seatLabel", { seatNo: seat.seatNo, state: t(`seatState.${look}`) })}
        aria-pressed={look === "selected"}
        aria-disabled={limited ? "true" : undefined}
        disabled={look !== "available" && look !== "selected"}
        onClick={() => {
          onToggle(seat);
        }}
        className={cn(
          SEAT_SIZE,
          "flex items-center justify-center rounded-field border text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:text-lead",
          SEAT_SWATCH[look],
          SEAT_TEXT[look],
          limited && "cursor-not-allowed border-divider bg-subtle text-faint hover:border-divider",
        )}
      >
        {seat.seatNo}
      </button>
    );
  };

  return (
    <section
      aria-label={t("mapLabel", { type: tType(map.trip.busType), layout: map.layout })}
      data-testid="seat-map"
      className="flex flex-col items-center gap-1.5 overflow-hidden rounded-card border border-line bg-surface pb-3.5 lg:gap-2 lg:rounded-[1.75rem] lg:px-7 lg:pb-7 lg:shadow-sm"
    >
      <div className="mb-5.5 flex flex-col items-center gap-1.5 self-stretch pt-3.5 lg:-mx-7 lg:mb-3.5">
        <svg
          viewBox="0 0 300 34"
          preserveAspectRatio="none"
          aria-hidden="true"
          className="block h-8.5 w-full text-ink"
        >
          <path
            d="M2 32 Q150 -10 298 32"
            fill="none"
            stroke="currentColor"
            strokeWidth="5"
            strokeLinecap="round"
            vectorEffect="non-scaling-stroke"
          />
        </svg>
        <span className="text-[1.0625rem] leading-snug font-semibold lg:text-xl">{t("front")}</span>
      </div>
      {seatRows(map).map((row) => (
        <div key={row.no} className="flex items-center gap-1.5 lg:gap-2.5">
          <span aria-hidden="true" className="w-4 text-right text-xs text-muted lg:hidden">
            {row.no}
          </span>
          <div className="flex gap-1.5 lg:gap-2">
            {row.left.map((s, i) => cell(s, s?.seatNo ?? `${String(row.no)}-l${String(i)}`))}
          </div>
          <span aria-hidden="true" className="w-5.5 lg:w-11" />
          <div className="flex gap-1.5 lg:gap-2">
            {row.right.map((s, i) => cell(s, s?.seatNo ?? `${String(row.no)}-r${String(i)}`))}
          </div>
        </div>
      ))}
    </section>
  );
}
