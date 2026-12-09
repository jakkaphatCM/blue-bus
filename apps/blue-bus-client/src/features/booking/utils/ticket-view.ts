import { formatClock, type TimeLocale } from "@/lib/bangkok-time";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { isAxiosError } from "@/service/api";
import type { BookingLeg, Booking, Ticket, TicketStatus } from "@/types/booking";
import { ticketRows } from "./booking-display";

export interface TicketCardData {
  ticket: Ticket;
  /** 1-based position among all the booking's tickets. */
  index: number;
  count: number;
  /** The booking's one trip. */
  leg: BookingLeg;
  passengerName: string;
}

export type TicketTone = "live" | "used" | "off";

/** Tickets in the booking page's order: by passenger position, all on the booking's one trip. */
export function ticketCards(booking: Booking): TicketCardData[] {
  const leg = booking.legs[0];
  if (!leg) return [];
  const rows = ticketRows(booking);
  return rows.map(({ ticket, name }, i) => ({
    ticket,
    index: i + 1,
    count: rows.length,
    leg,
    passengerName: name,
  }));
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
