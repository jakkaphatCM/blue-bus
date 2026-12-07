import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { AdminSeat, AdminSeatMap } from "../types";
import { seatRows } from "../utils/seat-grid";
import { hasBooking, isSelectable, seatLook, type SeatLook } from "../utils/seat-select";

/** Background, border and text per look, shared by the seats and the legend swatches. */
export const SEAT_SWATCH: Record<SeatLook, string> = {
  available: "border-divider bg-surface text-ink",
  booked: "border-brand bg-brand text-brand-foreground",
  pending: "border-pending bg-pending-subtle text-pending-foreground",
  held: "border-held bg-held-subtle text-held-foreground",
  blocked: "seat-stripes border-line-strong text-muted",
};

const LOOKS: SeatLook[] = ["available", "booked", "pending", "held", "blocked"];

const SEAT_SIZE = "h-11 w-12 md:h-10 md:w-11";

export interface SeatMapGridProps {
  map: AdminSeatMap;
  selected: ReadonlySet<string>;
  /** False on a trip that is no longer scheduled: no seat can be picked. */
  editable: boolean;
  /** The booked or awaiting-payment seat whose booking is shown. */
  focused: string | null;
  onSeat: (seat: AdminSeat) => void;
}

/**
 * The bus front to back, each row split at the aisle (S1–S3). A free or
 * blocked seat is a toggle while the map is editable; a booked or
 * awaiting-payment seat opens its booking; a customer's hold is inert.
 */
export function SeatMapGrid({ map, selected, editable, focused, onSeat }: SeatMapGridProps) {
  const t = useTranslations("trips.seatsPage");

  const cell = (seat: AdminSeat | null, key: string) => {
    if (!seat) return <span key={key} aria-hidden="true" className={SEAT_SIZE} />;
    const look = seatLook(seat);
    const toggle = editable && isSelectable(seat);
    const opens = hasBooking(seat);
    const isSelected = toggle && selected.has(seat.seatNo);
    return (
      <button
        key={key}
        type="button"
        data-testid={`seat-${seat.seatNo}`}
        data-look={look}
        aria-label={t("seatLabel", { seatNo: seat.seatNo, state: t(`look.${look}`) })}
        aria-pressed={toggle ? isSelected : undefined}
        aria-expanded={opens ? focused === seat.seatNo : undefined}
        disabled={!toggle && !opens}
        onClick={() => {
          onSeat(seat);
        }}
        className={cn(
          SEAT_SIZE,
          "flex items-center justify-center rounded-field border text-caption font-semibold tabular-nums focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-default",
          SEAT_SWATCH[look],
          toggle && !isSelected && "hover:border-brand",
          (isSelected || (opens && focused === seat.seatNo)) &&
            "outline-3 outline-offset-1 outline-ink",
        )}
      >
        {seat.seatNo}
      </button>
    );
  };

  return (
    <div
      role="group"
      aria-label={t("mapLabel")}
      data-testid="seat-map"
      className="inline-grid gap-1.5 self-center"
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
          {t("front")}
        </span>
      </div>
      {seatRows(map).map((row) => (
        <div key={row.no} className="flex items-center gap-1.5">
          <span aria-hidden="true" className="w-5 text-right text-xs text-disabled">
            {row.no}
          </span>
          {row.left.map((s, i) => cell(s, s?.seatNo ?? `${String(row.no)}-l${String(i)}`))}
          <span aria-hidden="true" data-testid="seat-aisle" className="w-5" />
          {row.right.map((s, i) => cell(s, s?.seatNo ?? `${String(row.no)}-r${String(i)}`))}
        </div>
      ))}
    </div>
  );
}

/** What each seat colour means (five looks). */
export function SeatLegend() {
  const t = useTranslations("trips.seatsPage");
  return (
    <ul
      aria-label={t("legendLabel")}
      data-testid="seat-legend"
      className="flex flex-wrap gap-x-3.5 gap-y-2.5 text-xs text-muted"
    >
      {LOOKS.map((look) => (
        <li key={look} className="inline-flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className={cn("h-3.5 w-4 flex-none rounded border", SEAT_SWATCH[look])}
          />
          {t(`look.${look}`)}
        </li>
      ))}
    </ul>
  );
}
