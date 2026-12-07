"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { useManifest } from "../api/use-check-in";
import { CheckInTabs, type CheckInTab } from "./check-in-tabs";
import { HistoryPanel } from "./history-panel";
import { ManifestList } from "./manifest-list";

function BackLink({ tripId, label }: { tripId: string; label?: string }) {
  const t = useTranslations("checkIn.admin");
  return (
    <Link
      href={`/admin/trips/${tripId}`}
      data-testid="admin-passengers-back"
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-caption font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {label ?? t("backFallback")}
    </Link>
  );
}

/** `/admin/trips/[tripId]/passengers` (C10 right): the manifest and history, read-only. */
export function AdminPassengersPage({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const t = useTranslations("checkIn");
  const locale = useLocale() as Locale;
  // Polls like the Staff page so the Admin watches boarding live; it stops on a 404.
  const manifest = useManifest(tripId, { poll: true });
  const [tab, setTab] = useState<CheckInTab>("manifest");
  const [query, setQuery] = useState("");

  if (manifest.isPending) {
    return (
      <div
        aria-hidden="true"
        data-testid="admin-passengers-loading"
        className="flex flex-col gap-3"
      >
        <div className="h-8 w-64 animate-pulse rounded-field bg-divider/60" />
        <div className="h-40 animate-pulse rounded-card border border-line bg-surface" />
      </div>
    );
  }

  if (!manifest.data) {
    const notFound = parseApiError(manifest.error).status === 404;
    return (
      <div className="flex flex-col gap-4" data-testid="admin-passengers-page">
        <BackLink tripId={tripId} />
        {notFound ? (
          <div data-testid="admin-passengers-not-found" className="flex flex-col items-start gap-3">
            <p className="text-muted">{t("admin.notFound")}</p>
            <Link
              href="/admin/trips"
              className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline"
            >
              {t("admin.toTrips")}
            </Link>
          </div>
        ) : (
          <Alert tone="error" data-testid="admin-passengers-load-error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                onClick={() => {
                  void manifest.refetch();
                }}
              >
                {t("retry")}
              </Button>
            </div>
          </Alert>
        )}
      </div>
    );
  }

  const { trip } = manifest.data;
  return (
    <div className="flex flex-col gap-4" data-testid="admin-passengers-page">
      {/* C10: the crumb sits right above the title. */}
      <header className="flex flex-col gap-1">
        <BackLink
          tripId={tripId}
          label={t("admin.back", {
            time: formatTime(trip.departureAt),
            arrive: formatTime(trip.arrivalAt),
            date: formatTripDate(trip.departureAt, locale),
          })}
        />
        <h1 className="text-heading font-bold">{t("title")}</h1>
        <p className="text-sm text-muted">
          {routeLabel(trip.origin, trip.destination, locale)} · {trip.busPlate}
        </p>
      </header>
      <div className="flex min-w-0 flex-col gap-3 md:rounded-card md:border md:border-line md:bg-surface md:p-4">
        <CheckInTabs
          idPrefix="admin-passengers"
          tab={tab}
          onTab={setTab}
          manifestCount={manifest.data.total}
          historyCount={manifest.data.checkedIn}
        />
        <div
          role="tabpanel"
          id="admin-passengers-panel"
          aria-labelledby={`admin-passengers-tab-${tab}`}
          className="flex flex-col gap-3"
        >
          {tab === "manifest" ? (
            <ManifestList
              rows={manifest.data.rows}
              query={query}
              onQuery={setQuery}
              viewerId={viewerId}
              canCheckIn={false}
              busyTicketId={null}
            />
          ) : (
            <HistoryPanel tripId={tripId} viewerId={viewerId} />
          )}
        </div>
      </div>
    </div>
  );
}
