import { formatClock, type TimeLocale } from "@/lib/bangkok-time";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { isAxiosError } from "@/service/api";
import type { BookingLeg, Booking, Ticket, TicketStatus } from "@/types/booking";
import { ticketGroups } from "./booking-display";

export interface TicketCardData {
  ticket: Ticket;
  /** 1-based position among all the booking's tickets. */
  index: number;
  count: number;
  leg: BookingLeg;
  legIndex: number;
  passengerName: string;
}

export type TicketTone = "live" | "used" | "off";

/** Tickets in the booking page's order: by leg, then passenger position. */
export function ticketCards(booking: Booking): TicketCardData[] {
  const rows = ticketGroups(booking).flatMap(({ legIndex, tickets }) =>
    tickets.flatMap(({ ticket, name }) => {
      const leg = booking.legs[legIndex];
      return leg ? [{ ticket, legIndex, leg, passengerName: name }] : [];
    }),
  );
  return rows.map((row, i) => ({ ...row, index: i + 1, count: rows.length }));
}

/** 0-based card to open on: the first card of the earliest leg not yet departed, else 0. */
export function initialTicketIndex(cards: TicketCardData[], now: Date): number {
  let best = -1;
  let bestAt = Infinity;
  cards.forEach((card, i) => {
    const at = Date.parse(card.leg.trip.departureAt);
    if (at > now.getTime() && at < bestAt) {
      best = i;
      bestAt = at;
    }
  });
  return best === -1 ? 0 : best;
}

export function ticketTone(status: TicketStatus): TicketTone {
  switch (status) {
    case "valid":
      return "live";
    case "used":
      return "used";
    case "cancelled":
    case "expired":
      return "off";
  }
}

/** Bangkok HH:mm of a used ticket's check-in, or null when unknown or not used. */
export function checkedInClock(ticket: Ticket, locale: TimeLocale): string | null {
  return ticket.status === "used" && ticket.checkedInAt
    ? formatClock(ticket.checkedInAt, locale)
    : null;
}

export function pdfFilename(reference: string): string {
  return `bluebus-${reference}.pdf`;
}

/**
 * A failed `responseType: "blob"` download hands back the JSON error as a Blob;
 * parse it so the API's code survives.
 */
export async function pdfErrorFrom(error: unknown): Promise<ApiError> {
  if (isAxiosError<unknown>(error) && error.response?.data instanceof Blob) {
    try {
      const body: unknown = JSON.parse(await error.response.data.text());
      const parsed = Object.assign(Object.create(error) as object, {
        response: { ...error.response, data: body },
      });
      return parseApiError(parsed);
    } catch {
      return parseApiError(undefined);
    }
  }
  return parseApiError(error);
}
