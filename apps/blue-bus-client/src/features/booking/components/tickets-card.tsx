"use client";

import { useTranslations } from "next-intl";
import { useId } from "react";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import type { Booking, TicketStatus } from "@/types/booking";
import { ticketGroups } from "../utils/booking-display";
import { SeatChip } from "./seat-chip";

const TICKET_BADGE: Record<TicketStatus, string> = {
  valid: "border-success-border bg-success-subtle text-success-foreground",
  used: "border-line bg-neutral-subtle text-neutral-foreground",
  cancelled: "border-danger-border bg-danger-subtle text-danger-foreground",
  expired: "border-line bg-neutral-subtle text-neutral-foreground",
};

/** BKG-06: one row per ticket (passenger and seat per leg); the e-ticket view is feature 12. */
export function TicketsCard({ booking }: { booking: Booking }) {
  const t = useTranslations("payment");
  const tBooking = useTranslations("booking");
  const hintId = useId();
  const groups = ticketGroups(booking);
  const multiLeg = booking.legs.length > 1;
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
            {group.tickets.map(({ ticket, name, seatNo }) => (
              <li
                key={ticket.id}
                data-testid="ticket"
                data-status={ticket.status}
                className="flex items-center justify-between gap-3 text-lead"
              >
                <span className="flex min-w-0 items-center gap-2.5">
                  <SeatChip seatNo={seatNo} />
                  <span className="truncate">{name}</span>
                </span>
                <span
                  className={cn(
                    "flex-none rounded-full border px-2.5 py-1 text-caption font-semibold",
                    TICKET_BADGE[ticket.status],
                  )}
                >
                  {t(`ticketStatus.${ticket.status}`)}
                </span>
              </li>
            ))}
          </ul>
        </div>
      ))}
      <Button
        size="lg"
        block
        disabled
        data-testid="view-ticket"
        aria-describedby={hintId}
        className="font-semibold disabled:bg-divider disabled:text-neutral-foreground disabled:opacity-100"
      >
        {t("viewTicket")}
      </Button>
      <span id={hintId} className="-mt-1 text-center text-caption text-muted">
        {t("viewTicketHint")}
      </span>
    </section>
  );
}
