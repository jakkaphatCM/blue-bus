"use client";

import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDate, formatTripDay } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { Ticket, TicketStatus } from "@/types/booking";
import {
  checkedInClock,
  ticketTone,
  type TicketCardData,
  type TicketTone,
} from "../utils/ticket-view";
import { LiveClock } from "./live-clock";
import { TicketQr } from "./ticket-qr";

const HEAD: Record<TicketTone, string> = {
  live: "ticket-band animate-ticket-band text-brand-foreground motion-reduce:animate-none",
  used: "bg-neutral-foreground text-brand-foreground",
  off: "bg-line text-muted",
};

function StatusIcon({ path }: { path: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.6"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4.5 flex-none"
    >
      <path d={path} />
    </svg>
  );
}

/** The band on top: live (moving, dot, clock), used (slate, check) or off (grey). */
function TicketHead({ ticket }: { ticket: Ticket }) {
  const t = useTranslations("ticket");
  const locale = useTimeLocale();
  const { status } = ticket;
  const checkedIn = checkedInClock(ticket, locale);
  const tone = ticketTone(status);
  let lead: ReactNode;
  let side: ReactNode;
  if (tone === "live") {
    lead = (
      <span
        aria-hidden="true"
        className="ticket-dot size-2.5 flex-none animate-ticket-pulse rounded-full bg-success-border motion-reduce:animate-none"
      />
    );
    side = <LiveClock className="text-xl font-bold tracking-[0.02em]" />;
  } else if (tone === "used") {
    lead = <StatusIcon path="m5 12 4.5 4.5L19 7" />;
    side = (
      <span className="text-caption font-medium opacity-85">
        {checkedIn ? t("usedAt", { time: checkedIn }) : t("usedHint")}
      </span>
    );
  } else {
    lead = status === "cancelled" ? <StatusIcon path="M6 6l12 12M18 6 6 18" /> : null;
    side = <span className="text-caption font-medium">{t("void.unusable")}</span>;
  }
  return (
    <div
      className={cn(
        "flex h-13 items-center justify-between gap-3 rounded-t-[1.0625rem] px-4 font-semibold",
        HEAD[tone],
      )}
    >
      <span
        className={cn(
          "flex items-center gap-2 text-base",
          status === "cancelled" && "text-danger-foreground",
        )}
      >
        {lead}
        {t(`status.${status}`)}
      </span>
      {side}
    </div>
  );
}

/** M4/M4b: where the QR would be, for a ticket that has none. */
function VoidBox({ status }: { status: TicketStatus }) {
  const t = useTranslations("ticket");
  const cancelled = status === "cancelled";
  return (
    <div
      data-testid="ticket-void"
      className="flex size-[14.5rem] flex-col items-center justify-center gap-2 self-center rounded-xl border-2 border-dashed border-divider bg-subtle p-5 text-center text-sm leading-normal text-muted"
    >
      <b
        className={cn(
          "text-[1.75rem] leading-tight font-bold tracking-[0.04em]",
          cancelled ? "text-danger-foreground" : "text-muted",
        )}
      >
        {t(`status.${status}`)}
      </b>
      <span>
        {cancelled
          ? t("void.cancelled")
          : status === "expired"
            ? t("void.expired")
            : t("void.unusable")}
        <br />
        {t("void.noQr")}
      </span>
    </div>
  );
}

function Fact({ label, value, dim }: { label: string; value: string; dim: boolean }) {
  return (
    <div className="flex min-w-0 flex-col gap-px">
      <dt className="text-caption text-muted">{label}</dt>
      <dd className={cn("font-semibold break-words tabular-nums", dim && "text-faint")}>{value}</dd>
    </div>
  );
}

/**
 * One e-ticket (M1–M4b, D1): seat, leg and passenger, the QR (or why there is
 * none), a perforation, then route and trip facts. Long names and station
 * labels wrap; nothing truncates (Review Focus 1).
 */
export function ETicketCard({ card, reference }: { card: TicketCardData; reference: string }) {
  const t = useTranslations("ticket");
  const tBooking = useTranslations("booking");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const { ticket, leg } = card;
  const { trip } = leg;
  const dim = ticketTone(ticket.status) === "off";
  const returnLeg = card.legIndex > 0;
  const departs = `${formatTripDate(trip.departureAt, locale)} · ${formatClock(trip.departureAt, locale)}`;
  const arrives = `${formatTripDay(trip.arrivalAt, locale)} · ${formatClock(trip.arrivalAt, locale)}`;

  return (
    <article
      data-testid="e-ticket"
      data-status={ticket.status}
      className="relative rounded-[1.125rem] border border-line bg-surface shadow-ticket"
    >
      <TicketHead ticket={ticket} />
      <div className="flex flex-col gap-3 px-4.5 pt-4 pb-4.5">
        <div className="flex items-start justify-between gap-3">
          <div className="flex flex-col">
            <span className="text-caption font-medium text-muted">{t("seat")}</span>
            <span
              data-testid="ticket-seat"
              className={cn(
                "mt-1 text-[3.5rem] leading-none font-bold tracking-[0.02em] tabular-nums",
                dim && "text-faint",
              )}
            >
              {ticket.seatNo}
            </span>
          </div>
          <div className="flex flex-none flex-col items-end gap-1.5">
            <span
              className={cn(
                "rounded-full px-2.5 py-[0.1875rem] text-caption font-semibold",
                returnLeg
                  ? "bg-return-subtle text-return-foreground"
                  : "bg-brand-subtle text-brand-subtle-foreground",
              )}
            >
              {returnLeg ? t("leg.return") : t("leg.outbound")}
            </span>
            <span className="text-caption text-muted">
              {t("ticketOf", { index: card.index, count: card.count })}
            </span>
          </div>
        </div>
        <span
          data-testid="ticket-passenger"
          className={cn(
            "min-w-0 text-[1.3125rem] leading-[1.35] font-semibold [overflow-wrap:anywhere]",
            dim && "text-faint",
          )}
        >
          {card.passengerName}
        </span>
        {ticket.qrToken !== null ? (
          <div className="flex size-[14.5rem] items-center justify-center self-center rounded-xl border border-line bg-white">
            <TicketQr
              token={ticket.qrToken}
              label={t("qrLabel", { seat: ticket.seatNo })}
              className="size-[13.5rem]"
            />
          </div>
        ) : (
          <VoidBox status={ticket.status} />
        )}
      </div>
      {/* The perforation: a dashed rule with a half-circle notch at each edge. */}
      <div
        aria-hidden="true"
        className="relative mx-4.5 border-t-2 border-dashed border-line before:absolute before:-top-3 before:-left-[1.9375rem] before:size-[1.375rem] before:rounded-full before:border before:border-line before:bg-page before:content-[''] before:[clip-path:inset(0_0_0_50%)] after:absolute after:-top-3 after:-right-[1.9375rem] after:size-[1.375rem] after:rounded-full after:border after:border-line after:bg-page after:content-[''] after:[clip-path:inset(0_50%_0_0)]"
      />
      <div className="flex flex-col gap-2.5 px-4.5 pt-3.5 pb-4">
        <span
          data-testid="ticket-route"
          className={cn(
            "min-w-0 text-base leading-[1.45] font-semibold [overflow-wrap:anywhere]",
            dim && "text-faint",
          )}
        >
          {stationLabel(trip.origin, locale)}
          {/* Mobile breaks before the arrow (M1); desktop keeps one line (D1). */}
          <br className="lg:hidden" /> → {stationLabel(trip.destination, locale)}
        </span>
        <dl className="grid grid-cols-2 gap-x-3 gap-y-2 text-sm">
          <Fact label={t("departure")} value={departs} dim={dim} />
          <Fact label={t("arrival")} value={arrives} dim={dim} />
          <Fact label={t("reference")} value={reference} dim={dim} />
          <Fact
            label={t("bus")}
            value={tBooking("busLayout", { type: tType(trip.busType), layout: trip.layout })}
            dim={dim}
          />
        </dl>
      </div>
    </article>
  );
}
