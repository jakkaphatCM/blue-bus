"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { errorMessageKey } from "@/features/auth";
import type { TripOpsView } from "../types";
import { bookingCutoffPassed } from "../utils/trip-ops";
import { SwitchTrack } from "./toggle-switch";
import { BoxLabel, PageBox } from "./trip-parts";

/**
 * P1–P3 booking box. A scheduled trip before the cutoff has the open/close
 * switch; past the cutoff it reads "ปิดรับแล้ว"; any other status reads "ปิดแล้ว".
 */
export function TripBookingBox({
  trip,
  now,
  busy,
  errorCode,
  onToggle,
}: {
  trip: Pick<TripOpsView, "status" | "bookingOpen" | "departureAt">;
  /** When the server judged the trip (the read's time), epoch ms. */
  now: number;
  busy: boolean;
  /** Code of the last failed toggle, if any. */
  errorCode: string | null;
  onToggle: (open: boolean) => void;
}) {
  const t = useTranslations("trips.page.booking");
  const tRoot = useTranslations();
  const scheduled = trip.status === "scheduled";
  const switchable = scheduled && !bookingCutoffPassed(trip.departureAt, now);
  const gone = trip.status === "departed" || trip.status === "completed";
  return (
    <PageBox testId="trip-booking-box">
      <BoxLabel>{t("label")}</BoxLabel>
      {switchable ? (
        <>
          <button
            type="button"
            role="switch"
            aria-checked={trip.bookingOpen}
            aria-label={t("switch")}
            aria-busy={busy}
            disabled={busy}
            data-testid="trip-booking-switch"
            onClick={() => {
              onToggle(!trip.bookingOpen);
            }}
            className="mt-1 mb-1.5 flex min-h-touch items-center gap-2.5 self-start rounded-field font-bold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:opacity-60"
          >
            <span aria-hidden="true">{trip.bookingOpen ? t("open") : t("off")}</span>
            <SwitchTrack on={trip.bookingOpen} />
          </button>
          <p className="text-caption text-faint">{t("hint")}</p>
        </>
      ) : (
        <>
          <p className="mt-1 font-bold" data-testid="trip-booking-state">
            {scheduled ? t("cutoff") : t("closed")}
            {gone ? <span className="ml-1 font-normal text-faint">{t("departed")}</span> : null}
          </p>
          {scheduled ? <p className="mt-1 text-caption text-faint">{t("cutoffHint")}</p> : null}
        </>
      )}
      {errorCode ? (
        <Alert tone="error" className="mt-2.5" data-testid="trip-booking-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}
    </PageBox>
  );
}
