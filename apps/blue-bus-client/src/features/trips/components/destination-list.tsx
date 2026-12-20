"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { provinceName, stationName } from "@/lib/station-name";
import { useStations } from "../api/use-stations";
import { sortStations } from "../utils/station-filter";

/** More than this and the list stops being a glance; the picker has them all. */
const MAX_DESTINATIONS = 12;
const GRID = "grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-4 lg:gap-3.5";

export interface DestinationListProps {
  onPick: (stationId: string) => void;
}

/**
 * The stations we serve, as shortcuts that fill the search form's "to". When
 * they fail to load the form already says so, so this shows nothing.
 */
export function DestinationList({ onPick }: DestinationListProps) {
  const t = useTranslations("home.destinations");
  const locale = useTimeLocale();
  const stations = useStations();
  if (stations.isError || stations.data?.length === 0) return null;

  return (
    <section aria-labelledby="home-destinations" className="flex flex-col gap-4">
      <div className="flex flex-col gap-0.5">
        <h2 id="home-destinations" className="text-heading font-bold text-ink">
          {t("title")}
        </h2>
        <p className="text-sm text-muted">{t("hint")}</p>
      </div>
      {stations.data ? (
        <ul className={GRID}>
          {sortStations(stations.data, locale)
            .slice(0, MAX_DESTINATIONS)
            .map((station) => (
              <li key={station.id}>
                <button
                  type="button"
                  data-testid={`destination-${station.id}`}
                  onClick={() => {
                    onPick(station.id);
                  }}
                  className="group flex h-full w-full items-center justify-between gap-2 rounded-card border border-line bg-surface px-3.5 py-3 text-left transition-colors hover:border-brand hover:bg-brand-selected focus-visible:outline-2 focus-visible:outline-brand lg:px-4 lg:py-3.5"
                >
                  <span className="flex min-w-0 flex-col">
                    <span className="font-bold [overflow-wrap:anywhere] text-brand-subtle-foreground">
                      {provinceName(station, locale)}
                    </span>
                    <span className="text-caption text-muted">{stationName(station, locale)}</span>
                  </span>
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                    className="size-4.5 flex-none text-line-strong transition-colors group-hover:text-brand"
                  >
                    <path d="M5 12h14M13 6l6 6-6 6" />
                  </svg>
                </button>
              </li>
            ))}
        </ul>
      ) : (
        <div className={GRID} aria-hidden="true">
          {Array.from({ length: 8 }, (_, i) => (
            <div
              key={i}
              className="h-17 animate-pulse rounded-card bg-line motion-reduce:animate-none"
            />
          ))}
        </div>
      )}
    </section>
  );
}
