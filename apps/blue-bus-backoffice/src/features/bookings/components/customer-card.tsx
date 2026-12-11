"use client";

import { useTranslations } from "next-intl";
import type { BookingDetail } from "../types";
import { CardHead, DetailCard, Rows } from "./detail-parts";

/** The account behind the booking, then the contact given at booking time. */
export function CustomerCard({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings.detail.customer");
  const { customer, contact } = booking;
  return (
    <DetailCard testId="booking-customer-card">
      <CardHead title={t("title")} />
      <div className="flex flex-col text-sm">
        <b className="font-semibold break-words">{customer.name}</b>
        <span className="break-all text-muted">{customer.email}</span>
      </div>
      <div className="h-px bg-line" />
      <Rows
        rows={[
          [
            t("contact"),
            <span key="contact" className="flex flex-col">
              <span className="break-all">{contact.email}</span>
              <span className="tabular-nums">{contact.phone}</span>
            </span>,
          ],
        ]}
      />
    </DetailCard>
  );
}
