"use client";

import { useLocale, useTranslations } from "next-intl";
import { formatDateTimeWithYear, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { BookingDetail, TicketStatus } from "../types";
import { CardHead, DetailCard } from "./detail-parts";

const TICKET_TONE: Record<TicketStatus, string> = {
  valid: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  used: "border-success-border bg-success-subtle text-success-foreground",
  cancelled: "border-divider bg-page text-muted",
  expired: "border-divider bg-page text-muted",
};

/**
 * Passengers and their tickets: the ID's last 4 only (the API never sends
 * more), the seat, the ticket state and its check-in time. Below md the state
 * moves into the second line below md (D-m).
 */
export function PassengersCard({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings.detail.passengers");
  const locale = useLocale() as Locale;
  const seats = booking.legs[0]?.seats ?? [];
  return (
    <DetailCard testId="booking-passengers-card">
      {/* D-m titles it "ผู้โดยสาร (N)"; from md "ผู้โดยสารและตั๋ว" with "N คน" (D1). */}
      <CardHead
        title={
          <>
            <span className="md:hidden">
              {t("titleShort", { count: booking.passengers.length })}
            </span>
            <span className="max-md:hidden">{t("title")}</span>
          </>
        }
        aside={
          <span className="text-sm text-muted max-md:hidden">
            {t("count", { count: booking.passengers.length })}
          </span>
        }
      />
      <ol className="flex flex-col">
        {booking.passengers.map((p) => {
          const ticket = booking.tickets.find(
            (tk) => tk.passengerPosition === p.position && tk.legIndex === 0,
          );
          const seat =
            ticket?.seatNo ?? seats.find((s) => s.passengerPosition === p.position)?.seatNo;
          const state = ticket ? t(`ticket.${ticket.status}`) : t("noTicket");
          const id = t("id", { type: t(`idType.${p.idType}`), last4: p.idLast4 });
          return (
            <li
              key={p.position}
              className="grid grid-cols-[20px_minmax(0,1fr)_auto] items-center gap-x-3 border-t border-line py-2.5 first:border-t-0 md:grid-cols-[20px_minmax(0,1fr)_auto_auto]"
            >
              <span className="text-sm text-faint tabular-nums">{p.position}</span>
              <span className="flex min-w-0 flex-col">
                <b className="text-sm font-semibold break-words">{p.fullName}</b>
                <span className="text-caption text-muted tabular-nums">
                  {id}
                  <span className="md:hidden">{` · ${state}`}</span>
                </span>
                {ticket?.checkedInAt ? (
                  <span className="text-caption text-success-foreground tabular-nums">
                    {t("checkedIn", { time: formatDateTimeWithYear(ticket.checkedInAt, locale) })}
                  </span>
                ) : null}
              </span>
              {seat ? (
                <span
                  aria-label={t("seat", { seat })}
                  className="rounded-field border border-line px-2 py-0.5 text-center text-sm font-semibold tabular-nums"
                >
                  {seat}
                </span>
              ) : (
                <span />
              )}
              <span
                className={cn(
                  "inline-flex items-center justify-self-end rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap max-md:hidden",
                  ticket ? TICKET_TONE[ticket.status] : TICKET_TONE.expired,
                )}
              >
                {state}
              </span>
            </li>
          );
        })}
      </ol>
    </DetailCard>
  );
}
