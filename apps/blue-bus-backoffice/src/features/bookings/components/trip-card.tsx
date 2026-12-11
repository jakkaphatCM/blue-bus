"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatDepartureWithYear, formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { BookingDetail } from "../types";
import { CardHead, DetailCard, LINK, Rows } from "./detail-parts";

/** The booking's trip (a booking has exactly one), with a link to the trip page. */
export function TripCard({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings.detail.trip");
  const locale = useLocale() as Locale;
  const trip = booking.legs[0]?.trip;
  if (!trip) return null;
  const type = t(`busType.${trip.busType}`);
  return (
    <DetailCard testId="booking-trip-card">
      <CardHead
        title={t("title")}
        aside={
          <Link href={`/admin/trips/${encodeURIComponent(trip.id)}`} className={LINK}>
            {t("open")} <span aria-hidden="true">›</span>
          </Link>
        }
      />
      <p
        className={cn(
          "text-base leading-snug font-semibold lg:text-lg",
          booking.tripStatus === "cancelled" && "text-faint line-through",
        )}
      >
        {routeLabel(trip.origin, trip.destination, locale)}
      </p>
      {/* D-m: one summary line below md, the label/value rows from md (D1). */}
      <p className="text-sm text-muted tabular-nums md:hidden">
        {t("summary", {
          departure: formatDepartureWithYear(trip.departureAt, locale),
          arrival: formatTime(trip.arrivalAt),
          type,
          capacity: trip.capacity,
        })}
        {` · ${t(`tripStatus.${booking.tripStatus}`)}`}
      </p>
      <div className="max-md:hidden">
        <Rows
          rows={[
            [
              t("departure"),
              <span key="dep" className="tabular-nums">
                {formatDepartureWithYear(trip.departureAt, locale)}
              </span>,
            ],
            [
              t("arrival"),
              <span key="arr" className="tabular-nums">
                {formatDepartureWithYear(trip.arrivalAt, locale)}
              </span>,
            ],
            [t("bus"), t("busValue", { type, capacity: trip.capacity, plate: booking.busPlate })],
            [t("status"), t(`tripStatus.${booking.tripStatus}`)],
          ]}
        />
      </div>
    </DetailCard>
  );
}
