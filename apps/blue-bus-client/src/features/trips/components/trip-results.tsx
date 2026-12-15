"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatTripDate } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { useStations } from "../api/use-stations";
import { useTripSearch } from "../api/use-trip-search";
import { toSearchUrl, type SearchCriteria } from "../utils/search-params";
import { useTripFilters } from "../hooks/use-trip-filters";
import { FilterControls } from "./filter-controls";
import { FilterSidebar } from "./filter-sidebar";
import { EmptyResults, NoMatchResults, ResultsError, SkeletonList } from "./results-states";
import { useSearchNavigation } from "./search-pending";
import { RoundTripResults } from "./round-trip-results";
import { TripCard } from "./trip-card";

export interface TripResultsProps {
  criteria: SearchCriteria;
  /** The chosen outbound trip of a round trip. */
  outId?: string | null;
}

/** The search results: loading skeleton, empty, error with retry, or the list. */
export function TripResults({ criteria, outId }: TripResultsProps) {
  const t = useTranslations("trips");
  // A new search was submitted: the list below is stale until the new route renders.
  const { pending } = useSearchNavigation();
  if (pending) {
    return (
      <section
        aria-label={t("title")}
        data-testid="trip-results"
        className="flex flex-col gap-2.5 lg:gap-3"
      >
        <SkeletonList />
      </section>
    );
  }
  // Keyed by the url so a new search or a changed outbound clears the return choice.
  if (criteria.returnDate) {
    return (
      <RoundTripResults key={toSearchUrl(criteria, outId)} criteria={criteria} outId={outId} />
    );
  }
  return <OneWayResults criteria={criteria} />;
}

function OneWayResults({ criteria }: { criteria: SearchCriteria }) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const search = useTripSearch(criteria);
  const stations = useStations();

  const trips = search.data;
  const filters = useTripFilters("out", trips);
  const origin = stations.data?.find((s) => s.id === criteria.from);
  const destination = stations.data?.find((s) => s.id === criteria.to);
  const date = formatTripDate(criteria.date, locale);
  const countText = trips
    ? filters.activeCount > 0
      ? t("filters.countFiltered", { shown: filters.visible.length, total: trips.length, date })
      : t("count", { count: trips.length, date })
    : "";

  const routeBar =
    origin && destination ? (
      <div className="hidden items-center justify-between rounded-card border border-line bg-surface px-5 py-4 lg:flex">
        <span className="text-[1.0625rem] font-semibold text-brand-subtle-foreground">
          {t("route", {
            from: stationLabel(origin, locale),
            to: stationLabel(destination, locale),
          })}
        </span>
        <span className="text-sm text-muted">{countText}</span>
      </div>
    ) : null;

  let body;
  if (search.isPending) body = <SkeletonList />;
  else if (search.isError) {
    body = <ResultsError error={search.error} onRetry={() => void search.refetch()} />;
  } else if (search.data.length === 0) body = <EmptyResults />;

  return (
    <section
      aria-label={t("title")}
      data-testid="trip-results"
      className="flex flex-col gap-2.5 lg:gap-3"
    >
      <div className="flex items-baseline justify-between">
        <h1 className="text-lg font-bold lg:text-xl">{t("title")}</h1>
        <span className="text-caption text-muted lg:hidden" aria-hidden="true">
          {countText}
        </span>
      </div>
      <span className="sr-only" aria-live="polite">
        {countText}
      </span>

      {body !== undefined ? (
        <>
          {routeBar}
          {body}
        </>
      ) : (
        <div className="lg:grid lg:grid-cols-[15rem_minmax(0,1fr)] lg:items-start lg:gap-5">
          <FilterSidebar
            leg="out"
            filters={filters.effective}
            facets={filters.facets}
            activeCount={filters.activeCount}
            onChange={filters.setFilters}
            onClear={filters.clear}
          />
          <div className="flex min-w-0 flex-col gap-2.5 lg:gap-3">
            {routeBar}
            <FilterControls leg="out" state={filters} sidebar />
            {filters.visible.length === 0 ? (
              <NoMatchResults total={filters.facets.total} onClear={filters.clear} />
            ) : (
              <ul aria-label={t("listLabel")} className="flex flex-col gap-2.5">
                {filters.visible.map((trip) => (
                  <TripCard key={trip.id} trip={trip} narrow />
                ))}
              </ul>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
