"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { DESKTOP_MEDIA, useMediaQuery } from "@/hooks/use-media-query";
import { cn } from "@/lib/utils";
import { TRIP_SORTS, type TripSort } from "../utils/trip-filters";
import { ModalDialog } from "./filter-sheet";

export interface SortControlProps {
  sort: TripSort;
  onChange: (next: TripSort) => void;
}

/** From lg a labelled select; below lg a button that opens a bottom sheet of radios. */
export function SortControl({ sort, onChange }: SortControlProps) {
  const t = useTranslations("trips.filters");
  const selectId = useId();
  const titleId = useId();
  const [open, setOpen] = useState(false);
  const opener = useRef<HTMLButtonElement>(null);
  const wide = useMediaQuery(DESKTOP_MEDIA);
  // From lg the sheet is hidden and the select takes over: close it so the page is not left inert.
  useEffect(() => {
    if (wide) setOpen(false);
  }, [wide]);

  return (
    <>
      <div className="hidden items-center justify-end gap-2 lg:flex">
        <label htmlFor={selectId} className="text-sm text-muted">
          {t("sort")}
        </label>
        <div className="relative">
          <select
            id={selectId}
            data-testid="sort-select"
            value={sort}
            onChange={(e) => {
              const next = TRIP_SORTS.find((s) => s === e.target.value);
              if (next) onChange(next);
            }}
            // The native arrow sits on the rounded edge; draw our own inside the padding.
            className="h-10 cursor-pointer appearance-none rounded-full border border-line-strong bg-surface pr-9 pl-4 text-sm font-semibold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {TRIP_SORTS.map((s) => (
              <option key={s} value={s}>
                {t(`sorts.${s}`)}
              </option>
            ))}
          </select>
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 right-3.5 size-4 -translate-y-1/2 text-muted"
          >
            <path d="m6 9 6 6 6-6" />
          </svg>
        </div>
      </div>

      <button
        ref={opener}
        type="button"
        data-testid="sort-open"
        aria-haspopup="dialog"
        onClick={() => {
          setOpen(true);
        }}
        className="inline-flex min-h-touch items-center justify-center gap-1.5 rounded-full border border-line-strong bg-surface px-4 text-sm text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:hidden"
      >
        <span aria-hidden="true">↕</span>
        {t(`sorts.${sort}`)}
      </button>
      <ModalDialog
        open={open}
        onClose={() => {
          setOpen(false);
        }}
        labelledBy={titleId}
        testId="sort-sheet"
        triggerRef={opener}
        className="lg:hidden"
      >
        <h2 id={titleId} className="m-0 text-base font-semibold">
          {t("sort")}
        </h2>
        <div role="radiogroup" aria-labelledby={titleId} className="flex flex-col">
          {TRIP_SORTS.map((s) => (
            <label
              key={s}
              className={cn(
                "flex min-h-touch cursor-pointer items-center justify-between gap-2 border-b border-line py-2.5 text-sm last:border-b-0 has-focus-visible:outline-2 has-focus-visible:outline-brand",
                s === sort && "font-semibold text-brand",
              )}
            >
              <input
                type="radio"
                name="trip-sort"
                value={s}
                checked={s === sort}
                data-testid={`sort-option-${s}`}
                onChange={() => {
                  onChange(s);
                  setOpen(false);
                }}
                className="sr-only"
              />
              <span>{t(`sorts.${s}`)}</span>
              {s === sort ? <span aria-hidden="true">✓</span> : null}
            </label>
          ))}
        </div>
      </ModalDialog>
    </>
  );
}
