"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import { SEARCH_MAX } from "../utils/filters";

/** A typed search applies after this pause, or at once on Enter. */
export const SEARCH_DEBOUNCE_MS = 400;

/** The search as the URL keeps it: trimmed, at most SEARCH_MAX characters. */
function normalize(text: string): string {
  return Array.from(text.trim()).slice(0, SEARCH_MAX).join("");
}

function SearchIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="pointer-events-none absolute top-1/2 left-3.5 size-4.5 -translate-y-1/2 text-muted"
    >
      <circle cx="11" cy="11" r="7" />
      <path d="m20 20-3.5-3.5" />
    </svg>
  );
}

export interface SearchBoxProps {
  /** The applied search (the URL's `q`). */
  value: string;
  onSearch: (q: string) => void;
  className?: string;
}

/**
 * One field for a booking code, a passenger name or a customer email. What is
 * typed applies after 400 ms or on Enter; a change of the URL from elsewhere
 * (clearing everything) replaces the text.
 */
export function SearchBox({ value, onSearch, className }: SearchBoxProps) {
  const t = useTranslations("bookings.filters");
  const [text, setText] = useState(value);
  const [applied, setApplied] = useState(value);
  if (applied !== value) {
    // The URL moved: show it, unless it is what was just typed.
    setApplied(value);
    if (normalize(text) !== value) setText(value);
  }
  const onSearchRef = useRef(onSearch);
  useEffect(() => {
    onSearchRef.current = onSearch;
  });

  useEffect(() => {
    const next = normalize(text);
    if (next === value) return;
    const timer = setTimeout(() => {
      onSearchRef.current(next);
    }, SEARCH_DEBOUNCE_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [text, value]);

  return (
    <form
      role="search"
      className={cn("flex flex-col gap-1.5", className)}
      onSubmit={(event) => {
        event.preventDefault();
        const next = normalize(text);
        if (next !== value) onSearch(next);
      }}
    >
      <label htmlFor="booking-search" className="text-sm font-medium max-lg:sr-only">
        {t("search")}
      </label>
      <div className="relative">
        <SearchIcon />
        <input
          id="booking-search"
          data-testid="booking-search"
          type="search"
          enterKeyHint="search"
          autoComplete="off"
          placeholder={t("searchPlaceholder")}
          value={text}
          onChange={(event) => {
            setText(event.target.value);
          }}
          className="h-11 w-full rounded-field border border-line-strong bg-surface pr-3 pl-10 text-base text-ink placeholder:text-faint focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand lg:text-sm"
        />
      </div>
    </form>
  );
}
