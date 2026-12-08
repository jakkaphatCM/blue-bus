"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { formatTripDate } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { useStations } from "../api/use-stations";
import { useTripSearch } from "../api/use-trip-search";
import type { SearchCriteria } from "../utils/search-params";
import { TripCard } from "./trip-card";

function SkeletonCard() {
  return <li className="h-31 animate-pulse rounded-card border border-line bg-surface lg:h-22.5" />;
}

export interface TripResultsProps {
  criteria: SearchCriteria;
  /** The chosen outbound trip of a round trip. Not used yet. */
  outId?: string | null;
}

/** The search results: loading skeleton, empty, error with retry, or the list. */
export function TripResults({ criteria }: TripResultsProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const { formError } = useErrorText();
  const search = useTripSearch(criteria);
  const stations = useStations();

  const trips = search.data;
  const origin = stations.data?.find((s) => s.id === criteria.from);
  const destination = stations.data?.find((s) => s.id === criteria.to);
  const countText = trips
    ? t("count", { count: trips.length, date: formatTripDate(criteria.date, locale) })
    : "";

  return (
    <section
      aria-label={t("title")}
      data-testid="trip-results"
      className="flex flex-col gap-2.5 lg:gap-3"
    >
      <div className="flex items-baseline justify-between">
        <h1 className="text-lg font-bold lg:text-xl">{t("title")}</h1>
        <span className="text-caption text-muted lg:hidden" aria-live="polite">
          {countText}
        </span>
      </div>

      {origin && destination ? (
        <div className="hidden items-center justify-between rounded-card border border-line bg-surface px-5 py-4 lg:flex">
          <span className="text-[1.0625rem] font-semibold text-brand-subtle-foreground">
            {t("route", {
              from: stationLabel(origin, locale),
              to: stationLabel(destination, locale),
            })}
          </span>
          <span className="text-sm text-muted">{countText}</span>
        </div>
      ) : null}

      {search.isPending ? (
        <ul aria-label={t("loading")} aria-busy="true" className="flex flex-col gap-2.5">
          <SkeletonCard />
          <SkeletonCard />
        </ul>
      ) : search.isError ? (
        <Alert tone="error" data-testid="trip-results-error" className="items-center">
          <span className="flex flex-wrap items-center justify-between gap-3">
            <span>
              {parseApiError(search.error).status === 400
                ? formError("VALIDATION_FAILED")
                : t("error")}
            </span>
            <Button
              intent="outline"
              size="sm"
              data-testid="trip-results-retry"
              onClick={() => void search.refetch()}
            >
              {t("retry")}
            </Button>
          </span>
        </Alert>
      ) : trips?.length === 0 ? (
        <div
          data-testid="trip-results-empty"
          className="flex flex-col gap-1.5 rounded-card border border-line bg-surface px-4 py-6 text-center lg:py-10"
        >
          <p className="text-base font-semibold">{t("emptyTitle")}</p>
          <p className="text-sm leading-relaxed text-muted">{t("emptyHint")}</p>
        </div>
      ) : (
        <ul aria-label={t("listLabel")} className="flex flex-col gap-2.5">
          {trips?.map((trip) => (
            <TripCard key={trip.id} trip={trip} />
          ))}
        </ul>
      )}
    </section>
  );
}
