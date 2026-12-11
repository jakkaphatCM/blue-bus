"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import { formatDepartureWithYear, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { BookingListItem } from "../types";
import { bookingHref } from "../utils/filters";
import {
  BookingStatusBadge,
  isMutedStatus,
  PaymentStatusBadge,
  PendingRequestTag,
} from "./status-badge";

/** L-m: one booking as a card (below md); the whole card opens the booking. */
export function BookingCard({ item }: { item: BookingListItem }) {
  const t = useTranslations("bookings");
  const locale = useLocale() as Locale;
  const muted = isMutedStatus(item.status);
  return (
    <li>
      <article
        data-testid="booking-card"
        className="relative flex flex-col gap-2 rounded-card border border-line bg-surface px-4 py-3.5 focus-within:border-brand"
      >
        <div className="flex items-center justify-between gap-2">
          <Link
            href={bookingHref(item.id)}
            data-testid="booking-link"
            className={cn(
              "text-lg font-bold tracking-widest tabular-nums no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
              muted ? "text-faint" : "text-brand-hover",
            )}
          >
            {item.reference}
          </Link>
          <BookingStatusBadge status={item.status} />
        </div>
        <span className={cn("text-lead leading-snug font-semibold", muted && "text-faint")}>
          {routeLabel(item.trip.origin, item.trip.destination, locale)}
        </span>
        <span className="text-caption text-muted tabular-nums">
          {formatDepartureWithYear(item.trip.departureAt, locale)}
        </span>
        {item.hasPendingRequest ? <PendingRequestTag /> : null}
        <div className="flex items-center justify-between gap-2 border-t border-line pt-2 text-caption text-muted">
          <span className="flex min-w-0 flex-col gap-0.5">
            <span className="truncate">{item.customer.name}</span>
            {item.matchedPassenger ? (
              <span data-testid="booking-matched">
                {t("matchedPassenger", { name: item.matchedPassenger })}
              </span>
            ) : null}
          </span>
          <span className="flex flex-none items-center gap-1.5">
            <b className="text-sm font-bold text-ink tabular-nums">
              {formatCurrency(Number(item.total))}
            </b>
            <PaymentStatusBadge status={item.paymentStatus} />
          </span>
        </div>
      </article>
    </li>
  );
}
