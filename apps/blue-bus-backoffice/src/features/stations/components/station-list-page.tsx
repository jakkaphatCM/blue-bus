"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { CatalogueSearch } from "@/components/catalogue-search";
import { catalogueQueryHref } from "@/lib/catalogue-query";
import { cn } from "@/lib/utils";
import { useStationList } from "../api/use-stations";
import type { CatalogueCounts, CatalogueQuery, CatalogueStatus } from "../types";
import { StationCard } from "./station-card";
import { StationFormDialog } from "./station-form-dialog";
import { StationTable } from "./station-table";

const BASE = "/admin/stations";
const TABS: readonly CatalogueStatus[] = ["active", "inactive"];

function Tabs({ query, counts }: { query: CatalogueQuery; counts: CatalogueCounts | undefined }) {
  const t = useTranslations("stations");
  return (
    <nav
      aria-label={t("tabs.label")}
      className="flex gap-1 self-start rounded-xl bg-divider/60 p-1 max-md:self-stretch"
    >
      {TABS.map((status) => (
        <Link
          key={status}
          href={catalogueQueryHref(BASE, { q: query.q, status })}
          aria-current={status === query.status ? "page" : undefined}
          data-testid={`station-tab-${status}`}
          className={cn(
            "flex min-h-10 flex-1 items-center justify-center rounded-lg px-3.5 text-lead font-semibold whitespace-nowrap no-underline hover:no-underline",
            status === query.status ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
          )}
        >
          {counts ? t(`tabs.${status}`, { count: counts[status] }) : t(`status.${status}`)}
        </Link>
      ))}
    </nav>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="station-loading">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/** STN-02: the station list, its status tabs (with counts) and search. */
export function StationListPage({ query }: { query: CatalogueQuery }) {
  const t = useTranslations("stations");
  const list = useStationList(query);
  const router = useRouter();
  const [creating, setCreating] = useState(false);
  const items = list.data?.items ?? [];

  return (
    <div data-testid="station-list" className="flex flex-1 flex-col gap-4 lg:gap-5">
      <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
          <p className="text-lead text-muted max-md:hidden">{t("subtitle")}</p>
        </div>
        <Button
          data-testid="station-create-open"
          className="max-md:h-field max-md:w-full max-md:text-base md:flex-none"
          onClick={() => {
            setCreating(true);
          }}
        >
          {t("create")}
        </Button>
      </div>
      <div className="flex flex-col gap-3 md:flex-row md:items-center">
        <Tabs query={query} counts={list.data?.counts} />
        <CatalogueSearch
          id="station-search"
          label={t("search.label")}
          placeholder={t("search.placeholder")}
          value={query.q}
          onSearch={(q) => {
            router.replace(catalogueQueryHref(BASE, { ...query, q }), { scroll: false });
          }}
          className="md:w-90"
        />
      </div>
      {/* The skeleton is for the first load only: a new search or tab keeps the previous rows, dimmed. */}
      {/* Only this summary is live: announcing the whole region would read every row again. */}
      <p role="status" className="sr-only" data-testid="station-result-count">
        {list.data && !list.isPlaceholderData ? t("resultCount", { count: items.length }) : ""}
      </p>
      <div
        aria-busy={list.isPending || list.isPlaceholderData}
        className={cn("flex flex-col gap-4", list.isPlaceholderData && "opacity-60")}
      >
        {list.isPending ? <Skeleton /> : null}
        {list.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void list.refetch()}>
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : null}
        {list.data && !list.isPlaceholderData && items.length === 0 ? (
          <div
            data-testid="station-empty"
            className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
          >
            {query.q ? t("empty.search", { q: query.q }) : t(`empty.${query.status}`)}
          </div>
        ) : null}
        {items.length > 0 ? (
          <>
            <div className="max-md:hidden">
              <StationTable items={items} />
            </div>
            <ul className="flex flex-col gap-3 md:hidden">
              {items.map((station) => (
                <StationCard key={station.id} station={station} />
              ))}
            </ul>
          </>
        ) : null}
      </div>
      {creating ? (
        <StationFormDialog
          onClose={() => {
            setCreating(false);
          }}
          onSaved={(station) => {
            setCreating(false);
            router.push(`/admin/stations/${station.id}`);
          }}
        />
      ) : null}
    </div>
  );
}
