import type { Seat } from "../types";

/** How a seat is drawn. `closed`: free, but the trip no longer takes online bookings. */
export type SeatLook = "available" | "selected" | "held" | "booked" | "blocked" | "closed";

/** Background and border per look, shared by the seats and the legend swatches. */
export const SEAT_SWATCH: Record<SeatLook, string> = {
  available: "border-line-strong bg-surface",
  selected: "border-brand bg-brand",
  held: "border-warn-border bg-warn-subtle",
  booked: "border-divider bg-divider",
  blocked: "seat-stripes border-dashed border-line-strong",
  closed: "border-divider bg-subtle",
};

export const SEAT_TEXT: Record<SeatLook, string> = {
  available: "text-ink hover:border-brand",
  selected: "text-brand-foreground",
  held: "text-warn-foreground",
  booked: "text-neutral-foreground",
  blocked: "text-muted",
  closed: "text-faint",
};

/**
 * The user's own held seats (`own`) look free, and blue once picked; every
 * free-looking seat turns `closed` when the trip is not bookable.
 */
export function seatLook(
  seat: Seat,
  selected: boolean,
  own: ReadonlySet<string>,
  bookable: boolean,
): SeatLook {
  const free = selected || seat.status === "available" || own.has(seat.seatNo);
  if (free && !bookable) return "closed";
  if (selected) return "selected";
  return free ? "available" : seat.status;
}
