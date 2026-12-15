"use client";

import { useTranslations } from "next-intl";
import type { FilterLeg, TripFacets, TripFilters } from "../utils/trip-filters";
import { FilterFields } from "./filter-fields";

export interface FilterSidebarProps {
  leg: FilterLeg;
  filters: TripFilters;
  facets: TripFacets;
  activeCount: number;
  onChange: (next: TripFilters) => void;
  onClear: () => void;
}

/** The desktop filter column: from lg, sticky beside the list. */
export function FilterSidebar({
  leg,
  filters,
  facets,
  activeCount,
  onChange,
  onClear,
}: FilterSidebarProps) {
  const t = useTranslations("trips.filters");
  return (
    <aside
      aria-label={leg === "ret" ? t("titleReturn") : t("title")}
      data-testid="filter-sidebar"
      className="sticky top-4 hidden w-60 flex-none flex-col gap-4 self-start rounded-card border border-line bg-surface p-4 lg:flex"
    >
      <div className="flex items-center justify-between gap-2">
        <h2 className="m-0 text-base font-semibold">
          {leg === "ret" ? t("titleReturn") : t("title")}
        </h2>
        {activeCount > 0 ? (
          <button
            type="button"
            data-testid="filter-clear"
            onClick={onClear}
            className="rounded-md text-sm text-brand underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {t("clear")}
          </button>
        ) : null}
      </div>
      <FilterFields filters={filters} facets={facets} onChange={onChange} variant="panel" />
    </aside>
  );
}
