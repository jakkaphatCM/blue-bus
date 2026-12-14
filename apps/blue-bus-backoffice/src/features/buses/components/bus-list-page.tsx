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
import { useBusList } from "../api/use-buses";
import type { BusListQuery, BusType, CatalogueCounts, CatalogueStatus } from "../types";
import { busHref } from "../utils/bus-form";
import { BusCard } from "./bus-card";
import { BusFormDialog } from "./bus-form-dialog";
import { BusTable } from "./bus-table";

const BASE = "/admin/buses";
const TABS: readonly CatalogueStatus[] = ["active", "inactive"];
const TYPES: readonly (BusType | "all")[] = ["all", "standard", "vip"];

function Tabs({ query, counts }: { query: BusListQuery; counts: CatalogueCounts | undefined }) {
  const t = useTranslations("buses");
  return (
    <nav
      aria-label={t("tabs.label")}
      className="flex gap-1 self-start rounded-xl bg-divider/60 p-1 max-md:self-stretch"
    >
      {TABS.map((status) => (
        <Link
          key={status}
          href={catalogueQueryHref(BASE, { ...query, status })}
          aria-current={status === query.status ? "page" : undefined}
          data-testid={`bus-tab-${status}`}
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

/** ทุกประเภท / มาตรฐาน / VIP: links, so the filter lives in the URL like the tab. */
function TypeChips({ query }: { query: BusListQuery }) {
  const t = useTranslations("buses");
  return (
    <nav aria-label={t("typeFilter.label")} className="flex gap-1.5">
      {TYPES.map((type) => {
        const current = (query.type ?? "all") === type;
        return (
          <Link
            key={type}
            href={catalogueQueryHref(BASE, {
              q: query.q,
              status: query.status,
              ...(type === "all" ? {} : { type }),
            })}
            // The tab is the page; a chip only marks the current filter.
            aria-current={current ? "true" : undefined}
            data-testid={`bus-type-${type}`}
            className={cn(
              "flex min-h-9 items-center rounded-full border px-3.5 text-sm font-semibold whitespace-nowrap no-underline hover:no-underline",
              current
                ? "border-ink bg-ink text-surface hover:text-surface"
                : "border-divider bg-surface text-muted hover:text-ink",
            )}
          >
            {type === "all" ? t("typeFilter.all") : t(`type.${type}`)}
          </Link>
        );
      })}
    </nav>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="bus-loading">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/** BUS-01: the bus list, its status tabs (with counts), plate search and type filter. */
export function BusListPage({ query }: { query: BusListQuery }) {
  const t = useTranslations("buses");
  const list = useBusList(query);
  const router = useRouter();
  const [creating, setCreating] = useState(false);
  const items = list.data?.items ?? [];

  return (
    <div data-testid="bus-list" className="flex flex-1 flex-col gap-4 lg:gap-5">
      <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
          <p className="text-lead text-muted max-md:hidden">{t("subtitle")}</p>
        </div>
        <Button
          data-testid="bus-create-open"
          className="max-md:h-field max-md:w-full max-md:text-base md:flex-none"
          onClick={() => {
            setCreating(true);
          }}
        >
          {t("create")}
        </Button>
      </div>
      <div className="flex flex-col gap-3 md:flex-row md:flex-wrap md:items-center">
        <Tabs query={query} counts={list.data?.counts} />
        <CatalogueSearch
          id="bus-search"
          label={t("search.label")}
          placeholder={t("search.placeholder")}
          value={query.q}
          onSearch={(q) => {
            router.replace(catalogueQueryHref(BASE, { ...query, q }), { scroll: false });
          }}
          className="md:w-75"
        />
        <TypeChips query={query} />
      </div>
      {/* The skeleton is for the first load only: a new search, tab or type keeps the previous rows, dimmed. */}
      {/* Only this summary is live: announcing the whole region would read every row again. */}
      <p role="status" className="sr-only" data-testid="bus-result-count">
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
            data-testid="bus-empty"
            className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
          >
            {query.q
              ? t("empty.search", { q: query.q })
              : query.type
                ? t("empty.filtered")
                : t(`empty.${query.status}`)}
          </div>
        ) : null}
        {items.length > 0 ? (
          <>
            <div className="max-md:hidden">
              <BusTable items={items} />
            </div>
            <ul className="flex flex-col gap-3 md:hidden">
              {items.map((bus) => (
                <BusCard key={bus.id} bus={bus} />
              ))}
            </ul>
          </>
        ) : null}
      </div>
      {creating ? (
        <BusFormDialog
          mode="create"
          onClose={() => {
            setCreating(false);
          }}
          onSaved={(bus) => {
            setCreating(false);
            router.push(busHref(bus.id));
          }}
        />
      ) : null}
    </div>
  );
}
