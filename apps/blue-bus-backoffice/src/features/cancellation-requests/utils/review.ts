import type {
  BookingLeg,
  CancellationCustomer,
  CancellationRequest,
  CancellationRequestStatus,
  PaymentStatus,
  ReviewBooking,
  Ticket,
} from "../types";

/** Earliest departure over the booking's legs: the request can be decided until then. */
export function firstDeparture(legs: readonly BookingLeg[]): string {
  let first = "";
  let firstMs = Infinity;
  for (const { trip } of legs) {
    const ms = Date.parse(trip.departureAt);
    if (ms < firstMs) {
      firstMs = ms;
      first = trip.departureAt;
    }
  }
  return first;
}

/** "6A, 6B" */
export function legSeats(leg: BookingLeg): string {
  return leg.seats.map((seat) => seat.seatNo).join(", ");
}

/** "6A, 6B และ 8A, 8B": every leg's seats, legs joined by `and`. */
export function seatsLabel(legs: readonly BookingLeg[], and: string): string {
  return legs.map(legSeats).join(` ${and} `);
}

export type TicketSummary =
  | { count: number; state: "none" | "all_valid" | "all_cancelled" }
  | { count: number; state: "checked_in"; used: number }
  | { count: number; state: "partly_valid"; valid: number };

/** The tickets line of the booking card; a used ticket blocks approval (checked_in). */
export function ticketSummary(tickets: readonly Ticket[]): TicketSummary {
  const count = tickets.length;
  if (count === 0) return { count, state: "none" };
  const of = (status: Ticket["status"]) => tickets.filter((t) => t.status === status).length;
  const used = of("used");
  if (used > 0) return { count, state: "checked_in", used };
  const valid = of("valid");
  if (valid === count) return { count, state: "all_valid" };
  if (of("cancelled") === count) return { count, state: "all_cancelled" };
  return { count, state: "partly_valid", valid };
}

export interface PaymentLine {
  amount: string;
  status: PaymentStatus;
  /** When it was paid or refunded; null while unpaid. */
  at: string | null;
}

/** The booking's own money line: its refund, else its paid share, else its payment summary. */
export function paymentLine(
  booking: Pick<ReviewBooking, "total" | "paymentStatus" | "refund" | "confirmedAt">,
): PaymentLine {
  if (booking.refund) {
    return { amount: booking.refund.amount, status: "refunded", at: booking.refund.refundedAt };
  }
  if (booking.paymentStatus === "succeeded") {
    return { amount: booking.total, status: "succeeded", at: booking.confirmedAt };
  }
  return { amount: booking.total, status: booking.paymentStatus, at: null };
}

/**
 * The customer's earlier requests by status: approved, rejected and withdrawn
 * always (the mockup's rows), pending and lapsed only when there are any.
 */
export function previousRows(
  previous: CancellationCustomer["previous"],
): { status: CancellationRequestStatus; count: number }[] {
  const always = new Set<CancellationRequestStatus>(["approved", "rejected", "withdrawn"]);
  const order: CancellationRequestStatus[] = [
    "pending",
    "approved",
    "rejected",
    "withdrawn",
    "lapsed",
  ];
  return order
    .filter((status) => always.has(status) || previous[status] > 0)
    .map((status) => ({ status, count: previous[status] }));
}

/** Approving is blocked once a passenger has checked in (the API answers CANCELLATION_NOT_ALLOWED). */
export function canApprove(tickets: readonly Ticket[]): boolean {
  return ticketSummary(tickets).state !== "checked_in";
}

/** Only a pending request takes a decision; the API shows a lapsed one as `lapsed`. */
export function isDecidable(request: CancellationRequest): boolean {
  return request.status === "pending";
}
