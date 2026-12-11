"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { useDownloadTickets } from "../hooks/use-download-tickets";
import type { BookingDetail } from "../types";

/**
 * "ดาวน์โหลดตั๋ว PDF": only when the booking has tickets. One request at a
 * time; a click while one runs is ignored.
 */
export function PdfButton({ booking, className }: { booking: BookingDetail; className?: string }) {
  const t = useTranslations("bookings.detail");
  const { download, busy, failed } = useDownloadTickets(booking.id, booking.reference);
  if (booking.tickets.length === 0) return null;
  return (
    <>
      <Button
        intent="outline"
        size="sm"
        data-testid="booking-pdf"
        aria-busy={busy}
        onClick={download}
        className={className}
      >
        {busy ? (
          t("pdfBusy")
        ) : (
          <>
            <span className="sm:hidden">{t("pdfShort")}</span>
            <span className="max-sm:hidden">{t("pdf")}</span>
          </>
        )}
      </Button>
      {failed ? (
        <p role="alert" className="w-full text-sm text-danger-foreground">
          {t("pdfError")}
        </p>
      ) : null}
    </>
  );
}
