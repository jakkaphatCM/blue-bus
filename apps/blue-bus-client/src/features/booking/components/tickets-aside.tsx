"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDate } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { TicketStatus } from "@/types/booking";
import type { TicketCardData } from "../utils/ticket-view";
import { SeatChip } from "./seat-chip";

// Same badges as the booking page's tickets card.
const TICKET_BADGE: Record<TicketStatus, string> = {
  valid: "border-success-border bg-success-subtle text-success-foreground",
  used: "border-line bg-neutral-subtle text-neutral-foreground",
  cancelled: "border-danger-border bg-danger-subtle text-danger-foreground",
  expired: "border-line bg-neutral-subtle text-neutral-foreground",
};

/** Cards in order, cut into runs of the same leg. */
function byLeg(cards: TicketCardData[]): { legIndex: number; items: [TicketCardData, number][] }[] {
  const groups: { legIndex: number; items: [TicketCardData, number][] }[] = [];
  cards.forEach((card, i) => {
    const last = groups.at(-1);
    if (last?.legIndex === card.legIndex) last.items.push([card, i]);
    else groups.push({ legIndex: card.legIndex, items: [[card, i]] });
  });
  return groups;
}

/** D1: every ticket grouped by leg; a row shows that ticket on the left. */
export function TicketsAside({
  cards,
  index,
  onSelect,
}: {
  cards: TicketCardData[];
  index: number;
  onSelect: (index: number) => void;
}) {
  const t = useTranslations("ticket");
  const tPay = useTranslations("payment");
  const locale = useTimeLocale();
  return (
    <section
      data-testid="tickets-aside"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 className="text-base font-semibold">{t("allTickets")}</h2>
        <span className="text-caption text-muted">{t("ticketCount", { count: cards.length })}</span>
      </div>
      <div className="flex flex-col gap-1.5">
        {byLeg(cards).map(({ legIndex, items }) => {
          const trip = items[0]?.[0].leg.trip;
          if (!trip) return null;
          return (
            <div key={legIndex} className="flex flex-col gap-1.5">
              <span className="mt-1 text-xs leading-normal font-semibold text-muted">
                {legIndex === 0 ? t("leg.outbound") : t("leg.return")} ·{" "}
                {formatTripDate(trip.departureAt, locale)} {formatClock(trip.departureAt, locale)} ·{" "}
                {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
              </span>
              <ul className="flex flex-col gap-1.5">
                {items.map(([card, i]) => (
                  <li key={card.ticket.id}>
                    <button
                      type="button"
                      aria-current={i === index ? "true" : undefined}
                      data-testid="tickets-aside-row"
                      onClick={() => {
                        onSelect(i);
                      }}
                      className={cn(
                        "flex w-full items-center justify-between gap-2.5 rounded-field border px-2.5 py-2 text-left text-lead focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
                        i === index
                          ? "border-brand-subtle-border bg-brand-subtle/40"
                          : "border-transparent hover:bg-subtle",
                      )}
                    >
                      <span className="flex min-w-0 items-center gap-2.5">
                        <SeatChip seatNo={card.ticket.seatNo} className="flex-none" />
                        <span className="min-w-0 [overflow-wrap:anywhere]">
                          {card.passengerName}
                        </span>
                      </span>
                      <span
                        className={cn(
                          "flex-none rounded-full border px-2.5 py-1 text-caption font-semibold",
                          TICKET_BADGE[card.ticket.status],
                        )}
                      >
                        {tPay(`ticketStatus.${card.ticket.status}`)}
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          );
        })}
      </div>
    </section>
  );
}
