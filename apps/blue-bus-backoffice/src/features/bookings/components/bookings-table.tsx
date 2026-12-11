"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import { formatDateTimeWithYear, formatDepartureWithYear, type Locale } from "@/lib/format-date";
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

const COLUMNS = [
  "reference",
  "customer",
  "trip",
  "status",
  "payment",
  "total",
  "createdAt",
] as const;

/** L1: the bookings as a table (from md); the whole row opens the booking. */
export function BookingsTable({ items }: { items: BookingListItem[] }) {
  const t = useTranslations("bookings");
  const locale = useLocale() as Locale;
  const th =
    "bg-page px-3.5 py-3 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-x-auto rounded-card border border-line bg-surface">
      <table className="w-full border-collapse text-sm" data-testid="bookings-table">
        <thead>
          <tr className="border-b border-line">
            {COLUMNS.map((c) => (
              <th key={c} scope="col" className={c === "total" ? `${th} text-right` : th}>
                {t(`columns.${c}`)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {items.map((item) => {
            const muted = isMutedStatus(item.status);
            return (
              <tr
                key={item.id}
                data-testid="booking-row"
                className="relative border-b border-line align-top last:border-b-0 focus-within:bg-brand-subtle hover:bg-brand-subtle"
              >
                <td className="px-3.5 py-3.5">
                  {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                  <Link
                    href={bookingHref(item.id)}
                    data-testid="booking-link"
                    className={cn(
                      "font-bold tracking-widest tabular-nums no-underline after:absolute after:inset-0 after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand",
                      muted ? "text-muted" : "text-brand-hover",
                    )}
                  >
                    {item.reference}
                  </Link>
                </td>
                <td className="max-w-56 min-w-40 px-3.5 py-3.5">
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <b
                      data-testid="booking-customer-name"
                      title={item.customer.name}
                      className="truncate font-semibold"
                    >
                      {item.customer.name}
                    </b>
                    <span
                      data-testid="booking-customer-email"
                      title={item.customer.email}
                      className="truncate text-caption text-muted"
                    >
                      {item.customer.email}
                    </span>
                    {item.matchedPassenger ? (
                      <span data-testid="booking-matched" className="text-caption text-muted">
                        {t("matchedPassenger", { name: item.matchedPassenger })}
                      </span>
                    ) : null}
                  </div>
                </td>
                <td className="px-3.5 py-3.5">
                  <div className="flex flex-col gap-0.5">
                    <span>{routeLabel(item.trip.origin, item.trip.destination, locale)}</span>
                    <span className="text-caption text-muted tabular-nums">
                      {formatDepartureWithYear(item.trip.departureAt, locale)}
                    </span>
                  </div>
                </td>
                <td className="min-w-40 px-3.5 py-3.5">
                  <div className="flex flex-col items-start gap-1.5">
                    <BookingStatusBadge status={item.status} />
                    {item.hasPendingRequest ? <PendingRequestTag /> : null}
                  </div>
                </td>
                <td className="px-3.5 py-3.5">
                  <PaymentStatusBadge status={item.paymentStatus} />
                </td>
                <td className="px-3.5 py-3.5 text-right whitespace-nowrap tabular-nums">
                  {formatCurrency(Number(item.total))}
                </td>
                <td className="px-3.5 py-3.5 text-caption whitespace-nowrap text-muted tabular-nums">
                  {formatDateTimeWithYear(item.createdAt, locale)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
