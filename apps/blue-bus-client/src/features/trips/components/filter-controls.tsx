"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { DESKTOP_MEDIA, useMediaQuery } from "@/hooks/use-media-query";
import type { UseTripFilters } from "../hooks/use-trip-filters";
import type { FilterLeg } from "../utils/trip-filters";
import { FilterButton, FilterSheet } from "./filter-sheet";
import { SortControl } from "./sort-control";

export interface FilterControlsProps {
  leg: FilterLeg;
  state: UseTripFilters;
  /**
   * True when a `FilterSidebar` holds the filters from lg: the filter button
   * (and its sheet) then exist below lg only.
   */
  sidebar: boolean;
  /** A visible count on the left (the polite live region elsewhere announces it). */
  summary?: string;
}

/**
 * The row above a results list: the filter button with its sheet and the sort
 * control. Kept mounted while the filters match nothing, so an open sheet stays open.
 */
export function FilterControls({ leg, state, sidebar, summary }: FilterControlsProps) {
  const t = useTranslations("trips.filters");
  const [open, setOpen] = useState(false);
  const opener = useRef<HTMLButtonElement>(null);
  const wide = useMediaQuery(DESKTOP_MEDIA);
  // From lg the side bar takes over: close the sheet so its fields are not mounted twice.
  useEffect(() => {
    if (sidebar && wide) setOpen(false);
  }, [sidebar, wide]);

  const { effective, facets, activeCount, visible, setFilters, clear } = state;

  return (
    <div className="flex flex-col gap-2 lg:flex-row lg:items-center lg:justify-between lg:gap-3">
      {summary ? (
        <span aria-hidden="true" className="text-sm text-muted">
          {summary}
        </span>
      ) : null}
      <div className="grid grid-cols-2 gap-2 lg:ml-auto lg:flex lg:items-center">
        <FilterButton
          ref={opener}
          activeCount={activeCount}
          onClick={() => {
            setOpen(true);
          }}
          className={sidebar ? "lg:hidden" : undefined}
        />
        <SortControl
          sort={effective.sort}
          onChange={(sort) => {
            setFilters({ ...effective, sort });
          }}
        />
      </div>
      <FilterSheet
        open={open}
        onClose={() => {
          setOpen(false);
        }}
        title={leg === "ret" ? t("titleReturn") : t("title")}
        filters={effective}
        facets={facets}
        activeCount={activeCount}
        shown={visible.length}
        onChange={setFilters}
        onClear={clear}
        triggerRef={opener}
      />
    </div>
  );
}
