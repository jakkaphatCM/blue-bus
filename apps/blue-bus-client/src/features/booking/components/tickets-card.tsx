"use client";

import { useTranslations } from "next-intl";
import Link from "next/link";
import { buttonVariants } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { TICKET_BADGE, ticketGroups } from "../utils/booking-display";
import { checkedInClock } from "../utils/ticket-view";
import { SeatChip } from "./seat-chip";
import { TicketsDownload } from "./tickets-download";

const CANCELLED_BADGE = "border-divider bg-neutral-subtle text-muted";

/**
 * BKG-06: one row per ticket (passenger and seat per leg); the links to the
 * e-ticket page and its PDF (M6, D2). A cancelled booking lists its tickets
 * as cancelled with no links (C4).
 */
export function TicketsCard({ booking }: { booking: Booking }) {
  const t = useTranslations("payment");
  const tBooking = useTranslations("booking");
  const locale = useTimeLocale();
  const groups = ticketGroups(booking);
  const multiLeg = booking.legs.length > 1;
  const cancelled = booking.status === "cancelled";
  return (
    <section
      data-testid="tickets-card"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 className="text-lead font-semibold">{t("ticketsTitle")}</h2>
        <span className="text-sm text-muted">
          {t("ticketsCount", { count: booking.tickets.length })}
        </span>
      </div>
      {groups.map((group) => (
        <div key={group.legIndex} className="flex flex-col gap-2.5">
          {multiLeg ? (
            <span className="text-caption font-semibold text-muted">
              {group.legIndex === 0 ? tBooking("outbound") : tBooking("return")}
            </span>
          ) : null}
          <ul className="flex flex-col gap-2.5">
            {group.tickets.map(({ ticket, name, seatNo }) => {
              const usedAt = checkedInClock(ticket, locale);
              return (
                <li
                  key={ticket.id}
                  data-testid="ticket"
                  data-status={ticket.status}
                  className="flex items-center justify-between gap-3 text-lead"
                >
                  <span className="flex min-w-0 items-center gap-2.5">
                    <SeatChip seatNo={seatNo} muted={cancelled} />
                    <span className={cn("truncate", cancelled && "text-faint")}>{name}</span>
                  </span>
                  <span
                    className={cn(
                      "flex-none rounded-full border px-2.5 py-1 text-caption font-semibold",
                      // A cancelled booking's whole list is greyed out (C4), not red.
                      cancelled ? CANCELLED_BADGE : TICKET_BADGE[ticket.status],
                    )}
                  >
                    {usedAt
                      ? t("ticketUsedAt", { time: usedAt })
                      : t(`ticketStatus.${ticket.status}`)}
                  </span>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
      {cancelled ? null : (
        <>
          <Link
            href={`/bookings/${encodeURIComponent(booking.id)}/tickets`}
            data-testid="view-ticket"
            className={cn(buttonVariants({ size: "lg", block: true }), "font-semibold")}
          >
            {t("viewTicket")}
          </Link>
          <TicketsDownload booking={booking} hint={false} testId="download-tickets" />
        </>
      )}
    </section>
  );
}
