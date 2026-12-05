"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useMemo, useState } from "react";
import { PageMain } from "@/components/page-main";
import type { Booking } from "@/types/booking";
import { useBooking } from "../api/use-bookings";
import { useDownloadTickets } from "../hooks/use-download-tickets";
import { useWakeLock } from "../hooks/use-wake-lock";
import { clampIndex } from "../utils/ticket-pager";
import { initialTicketIndex, ticketCards } from "../utils/ticket-view";
import { BookingLoadError, BookingLoading } from "./booking-states";
import { ETicketCard } from "./e-ticket-card";
import { TicketPager } from "./ticket-pager";
import { TicketsAside } from "./tickets-aside";
import { TicketsDownload } from "./tickets-download";

function bookingHref(bookingId: string): string {
  return `/bookings/${encodeURIComponent(bookingId)}`;
}

/** "รหัสการจอง BX7K2M · ไป-กลับ · 4 ใบ" */
function SubLine({ booking }: { booking: Booking }) {
  const t = useTranslations("ticket");
  return (
    <p className="-mt-2 text-sm text-muted">
      {t("referenceLabel")} <b className="font-bold tabular-nums">{booking.reference}</b> ·{" "}
      {booking.legs.length > 1 ? t("tripType.roundTrip") : t("tripType.oneWay")} ·{" "}
      {t("ticketCount", { count: booking.tickets.length })}
    </p>
  );
}

/**
 * The tickets of a booking that has some. Mobile: one card, the pager and the
 * PDF button (M1–M5). From lg: the card column on the left and, on the
 * right, every ticket by leg plus the PDF card (D1).
 */
function TicketsView({ booking }: { booking: Booking }) {
  const t = useTranslations("ticket");
  const cards = useMemo(() => ticketCards(booking), [booking]);
  // Opens on the earliest leg not yet departed (E3); later refetches keep the choice.
  const [picked, setPicked] = useState(() => initialTicketIndex(cards, new Date()));
  const index = clampIndex(picked, cards.length);
  useWakeLock(cards.some((c) => c.ticket.status === "valid" || c.ticket.status === "used"));
  // One download state for both variants (one is hidden by CSS), so crossing
  // the lg breakpoint mid-download cannot start a second request.
  const download = useDownloadTickets(booking);

  const slides = cards.map((card) => ({
    key: card.ticket.id,
    label: t("ticketOf", { index: card.index, count: card.count }),
    content: <ETicketCard card={card} reference={booking.reference} />,
  }));

  return (
    <div className="flex flex-col gap-3.5 lg:flex-row lg:items-start lg:gap-6">
      <div className="flex min-w-0 flex-col gap-3.5 lg:w-auth lg:flex-none">
        <TicketPager slides={slides} index={index} onIndexChange={setPicked} />
        <div className="lg:hidden">
          <TicketsDownload booking={booking} variant="inline" state={download} />
        </div>
      </div>
      <aside className="hidden min-w-0 flex-1 flex-col gap-3.5 lg:flex">
        <TicketsAside cards={cards} index={index} onSelect={setPicked} />
        <TicketsDownload booking={booking} variant="card" state={download} />
      </aside>
    </div>
  );
}

/** `/bookings/[bookingId]/tickets`: the booking's e-tickets (feature 12, E3–E5). */
export function TicketsPage({ bookingId }: { bookingId: string }) {
  const t = useTranslations("ticket");
  const router = useRouter();
  // E4: a status change made while the tab was in the background shows on return.
  const query = useBooking(bookingId, { refetchOnFocus: true });
  const booking = query.data;
  const noTickets = booking?.tickets.length === 0;

  // A booking without tickets (pending, expired) has nothing to show here.
  useEffect(() => {
    if (noTickets) router.replace(bookingHref(bookingId));
  }, [noTickets, bookingId, router]);

  let body;
  if (booking && !noTickets) {
    body = <TicketsView key={booking.id} booking={booking} />;
  } else if (query.isError && !booking) {
    body = <BookingLoadError error={query.error} onRetry={() => void query.refetch()} />;
  } else {
    body = <BookingLoading />;
  }

  return (
    <PageMain
      data-testid="tickets-page"
      className="gap-3.5 pt-4 pb-6 lg:max-w-240 lg:gap-4.5 lg:pt-7 lg:pb-10"
    >
      <Link
        href={bookingHref(bookingId)}
        className="-mt-1.5 -mb-2 -ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.4"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-4 flex-none"
        >
          <path d="M15 18l-6-6 6-6" />
        </svg>
        {t("back")}
      </Link>
      <h1 className="text-title font-bold">{t("title")}</h1>
      {booking && !noTickets ? <SubLine booking={booking} /> : null}
      {body}
    </PageMain>
  );
}
