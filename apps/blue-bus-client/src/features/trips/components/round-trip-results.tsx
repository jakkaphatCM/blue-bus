"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { LegChip, type LegTone } from "@/components/leg-chip";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatTripDate } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { seatsHref } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import { useStations } from "../api/use-stations";
import { useTripSearch } from "../api/use-trip-search";
import { hasSelectableReturn, returnCardState, selectedReturn } from "../utils/return-choice";
import { toSearchUrl, type SearchCriteria } from "../utils/search-params";
import { NoReturnNotice } from "./no-return-notice";
import { OutboundSummary } from "./outbound-summary";
import { EmptyResults, ResultsError, SkeletonList } from "./results-states";
import { RoundTripBar } from "./round-trip-bar";
import { RoundTripSteps } from "./round-trip-steps";
import { TripCard } from "./trip-card";

export interface RoundTripResultsProps {
  criteria: SearchCriteria;
  outId?: string | null;
}

/** Step 1 lists the outbound trips; with a valid `out`, step 2 lists the return trips. */
export function RoundTripResults({ criteria, outId }: RoundTripResultsProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const stations = useStations();
  const outSearch = useTripSearch({ from: criteria.from, to: criteria.to, date: criteria.date });
  const outbound = outSearch.data?.find((trip) => trip.id === outId) ?? null;
  const returnDate = criteria.returnDate ?? "";
  const retSearch = useTripSearch(
    outbound ? { from: criteria.to, to: criteria.from, date: returnDate } : null,
  );
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const origin = stations.data?.find((s) => s.id === criteria.from);
  const destination = stations.data?.find((s) => s.id === criteria.to);
  const route = (a: typeof origin, b: typeof origin) =>
    a && b ? t("route", { from: stationLabel(a, locale), to: stationLabel(b, locale) }) : "";

  const rets = retSearch.data ?? [];
  // A card that turned full after the click is no longer the selection.
  const selected = outbound ? selectedReturn(outbound, rets, selectedId) : null;
  const selectable = outbound ? hasSelectableReturn(outbound, rets) : false;

  function heading(tone: LegTone, label: string, text: string) {
    return (
      <h2 className="flex flex-wrap items-center gap-x-2 gap-y-1 text-base font-bold">
        <LegChip tone={tone}>{label}</LegChip>
        <span className="text-sm font-semibold text-brand-subtle-foreground">{text}</span>
      </h2>
    );
  }

  let body;
  if (outSearch.isPending) body = <SkeletonList />;
  else if (outSearch.isError) {
    body = <ResultsError error={outSearch.error} onRetry={() => void outSearch.refetch()} />;
  } else if (!outbound) {
    body =
      outSearch.data.length === 0 ? (
        <EmptyResults />
      ) : (
        <>
          {heading("outbound", t("outboundHeading"), route(origin, destination))}
          <ul aria-label={t("listLabel")} className="flex flex-col gap-2.5">
            {outSearch.data.map((trip) => (
              <TripCard
                key={trip.id}
                trip={trip}
                action={{ kind: "link", href: toSearchUrl(criteria, trip.id) }}
              />
            ))}
          </ul>
        </>
      );
  } else {
    body = (
      <>
        <OutboundSummary trip={outbound} changeHref={toSearchUrl(criteria)} />
        {heading("return", t("returnHeading"), route(destination, origin))}
        {retSearch.isPending ? (
          <SkeletonList />
        ) : retSearch.isError ? (
          <ResultsError error={retSearch.error} onRetry={() => void retSearch.refetch()} />
        ) : (
          <>
            {selectable ? null : (
              <NoReturnNotice returnDate={returnDate} oneWayHref={seatsHref(outbound.id)} />
            )}
            {rets.length > 0 ? (
              <ul aria-label={t("listLabel")} className="flex flex-col gap-2.5">
                {rets.map((trip) => {
                  const state = returnCardState(outbound, trip);
                  return (
                    <TripCard
                      key={trip.id}
                      trip={trip}
                      testId="return-card"
                      state={state}
                      narrow
                      action={{
                        kind: "select",
                        selected: trip.id === selected?.id,
                        onSelect: () => {
                          setSelectedId(trip.id);
                        },
                        blocked: state === "beforeArrival" ? "beforeArrival" : undefined,
                      }}
                    />
                  );
                })}
              </ul>
            ) : null}
          </>
        )}
      </>
    );
  }

  return (
    <section
      aria-label={t("title")}
      data-testid="trip-results"
      className={cn("flex flex-col gap-2.5 lg:gap-3", selected && "max-lg:pb-24")}
    >
      <h1 className="sr-only">{t("title")}</h1>
      <div
        className={cn(
          outbound && "lg:grid lg:grid-cols-[minmax(0,1fr)_21.25rem] lg:items-start lg:gap-5",
        )}
      >
        <div className="flex min-w-0 flex-col gap-2.5 lg:gap-3">
          <RoundTripSteps
            date={criteria.date}
            returnDate={returnDate}
            outbound={outbound}
            returnPending={selected === null}
          />
          {body}
        </div>
        {outbound && selected ? <RoundTripBar outbound={outbound} ret={selected} /> : null}
      </div>
      <span className="sr-only" aria-live="polite">
        {outbound && retSearch.data
          ? t("count", { count: rets.length, date: formatTripDate(returnDate, locale) })
          : ""}
      </span>
    </section>
  );
}
