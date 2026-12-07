import type { CountdownTone } from "@/lib/countdown";
import type {
  Booking,
  BookingPassenger,
  BookingStatus,
  Ticket,
  TicketStatus,
} from "@/types/booking";

/**
 * The status to show: the API's, except a pending booking whose countdown
 * has reached zero reads expired at once (BKG-05), before any refetch.
 */
export function shownBookingStatus(
  status: BookingStatus,
  tone: CountdownTone | null,
): BookingStatus {
  return status === "pending_payment" && tone === "expired" ? "expired" : status;
}

/** Passengers in form order, each with their seat on every leg. */
export function passengerSeats(
  booking: Booking,
): { passenger: BookingPassenger; seatNos: string[] }[] {
  return [...booking.passengers]
    .sort((a, b) => a.position - b.position)
    .map((passenger) => ({
      passenger,
      seatNos: booking.legs.flatMap((leg) =>
        leg.seats.filter((s) => s.passengerPosition === passenger.position).map((s) => s.seatNo),
      ),
    }));
}

export function bookingSeatNos(booking: Booking): string[] {
  return booking.legs.flatMap((leg) => leg.seats.map((s) => s.seatNo));
}

export function seatsHref(tripId: string): string {
  return `/trips/${encodeURIComponent(tripId)}/seats`;
}

/** The filled-in parts joined with " · "; empty when none is filled in. */
export function joinFilled(parts: string[]): string {
  return parts.filter((part) => part !== "").join(" · ");
}

export type BookingNotice = "confirmed" | "refund" | "expired";

/**
 * Which message the booking page leads with; null while pending or otherwise.
 * "Refund owed" is the API's `paymentStatus` summary, not re-derived here.
 */
export function bookingNotice(b: Booking): BookingNotice | null {
  if (b.status === "confirmed") return "confirmed";
  if (b.status !== "expired") return null;
  return b.paymentStatus === "refund_required" ? "refund" : "expired";
}

export interface TicketRow {
  ticket: Ticket;
  name: string;
  seatNo: string;
}

/** Tickets by leg (outbound first), each with its passenger's name by position. */
export function ticketGroups(booking: Booking): { legIndex: number; tickets: TicketRow[] }[] {
  const names = new Map(booking.passengers.map((p) => [p.position, p.fullName]));
  const groups = new Map<number, TicketRow[]>();
  const sorted = [...booking.tickets].sort(
    (a, b) => a.legIndex - b.legIndex || a.passengerPosition - b.passengerPosition,
  );
  for (const ticket of sorted) {
    const rows = groups.get(ticket.legIndex) ?? [];
    rows.push({ ticket, name: names.get(ticket.passengerPosition) ?? "", seatNo: ticket.seatNo });
    groups.set(ticket.legIndex, rows);
  }
  return [...groups].map(([legIndex, tickets]) => ({ legIndex, tickets }));
}

/** The ticket status badge, shared by the booking page and the ticket page. */
export const TICKET_BADGE: Record<TicketStatus, string> = {
  valid: "border-success-border bg-success-subtle text-success-foreground",
  used: "border-line bg-neutral-subtle text-neutral-foreground",
  cancelled: "border-danger-border bg-danger-subtle text-danger-foreground",
  expired: "border-line bg-neutral-subtle text-neutral-foreground",
};

/** An operator cancel reads red (danger), unlike the grey customer cancel. */
export const OPERATOR_BADGE = "border-danger-border bg-danger-subtle text-danger-foreground";

/** The booking status badge, shared by the booking page and the my-bookings list. */
export const BOOKING_BADGE: Record<BookingStatus, string> = {
  pending_payment: "border-warn-border bg-warn-subtle text-warn-foreground",
  expired: "border-danger-border bg-danger-subtle text-danger-foreground",
  confirmed: "border-success-border bg-success-subtle text-success-foreground",
  cancelled: "border-line bg-neutral-subtle text-neutral-foreground",
  completed: "border-line bg-neutral-subtle text-neutral-foreground",
};
