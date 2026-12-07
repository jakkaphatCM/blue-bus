"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { formatTime } from "@/lib/format-date";
import { useManifest } from "../api/use-check-in";

/** The Admin trip page's read-only passengers box (C10 left). */
export function TripPassengersBox({ tripId }: { tripId: string }) {
  const t = useTranslations("checkIn");
  const query = useManifest(tripId, { poll: false });
  const manifest = query.data;
  const cancelled = manifest?.trip.status === "cancelled";
  const label = manifest
    ? t("admin.summary", { done: manifest.checkedIn, total: manifest.total })
    : "";
  const pct =
    manifest && manifest.total > 0
      ? Math.min(100, Math.round((manifest.checkedIn / manifest.total) * 100))
      : 0;

  return (
    <section
      data-testid="trip-passengers-box"
      className="flex flex-col gap-2.5 rounded-card border border-line bg-surface p-3.5"
    >
      <h2 className="text-sm font-bold">{t("admin.box")}</h2>
      {query.isPending ? (
        <div
          aria-hidden="true"
          data-testid="trip-passengers-loading"
          className="h-10 animate-pulse rounded-field bg-divider/60"
        />
      ) : !manifest ? (
        <p data-testid="trip-passengers-error" className="text-sm text-muted">
          {t("admin.loadError")}
        </p>
      ) : (
        <>
          <b data-testid="trip-passengers-summary" className="text-sm tabular-nums">
            {label}
          </b>
          <div
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={Math.max(manifest.total, 1)}
            aria-valuenow={manifest.checkedIn}
            aria-label={label}
            className="h-2 overflow-hidden rounded-full bg-surface-sunken"
          >
            <div
              className="h-full rounded-full bg-success-border"
              style={{ width: `${String(pct)}%` }}
            />
          </div>
          <p data-testid="trip-passengers-window" className="text-caption text-muted">
            {cancelled
              ? t("window.cancelledChip")
              : t("window.openSince", { time: formatTime(manifest.opensAt) })}
          </p>
        </>
      )}
      <Link
        href={`/admin/trips/${tripId}/passengers`}
        data-testid="trip-passengers-link"
        className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline md:min-h-0"
      >
        {t("admin.link")} ›
      </Link>
    </section>
  );
}
