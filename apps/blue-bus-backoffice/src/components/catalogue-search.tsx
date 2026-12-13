"use client";

import { useEffect, useRef, useState } from "react";
import { parseCatalogueQuery } from "@/lib/catalogue-query";
import { cn } from "@/lib/utils";

/** A typed search applies after this pause, or at once on Enter. */
export const CATALOGUE_SEARCH_DEBOUNCE_MS = 400;

/** The search as the URL keeps it: trimmed and cut to 100 characters. */
function normalize(text: string): string {
  return parseCatalogueQuery({ q: text }).q;
}

export interface CatalogueSearchProps {
  id: string;
  label: string;
  placeholder: string;
  /** The applied search (the URL's `q`). */
  value: string;
  onSearch: (q: string) => void;
  className?: string;
}

/**
 * The search box of the station and route lists. What is typed applies after
 * 400 ms or on Enter. The text follows a URL change from elsewhere (a tab,
 * back/forward), but not the echo of its own search, so typing goes on
 * undisturbed while the page catches up.
 */
export function CatalogueSearch({
  id,
  label,
  placeholder,
  value,
  onSearch,
  className,
}: CatalogueSearchProps) {
  const [text, setText] = useState(value);
  const [applied, setApplied] = useState(value);
  const [sent, setSent] = useState<string | null>(null);
  if (applied !== value) {
    setApplied(value);
    if (value !== sent) setText(value);
    setSent(null);
  }
  const onSearchRef = useRef(onSearch);
  useEffect(() => {
    onSearchRef.current = onSearch;
  });
  const timerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  useEffect(() => {
    const next = normalize(text);
    if (next === value) return;
    const timer = setTimeout(() => {
      setSent(next);
      onSearchRef.current(next);
    }, CATALOGUE_SEARCH_DEBOUNCE_MS);
    timerRef.current = timer;
    return () => {
      clearTimeout(timer);
    };
  }, [text, value]);

  return (
    <form
      role="search"
      className={cn("relative", className)}
      onSubmit={(event) => {
        event.preventDefault();
        clearTimeout(timerRef.current);
        const next = normalize(text);
        if (next !== value) {
          setSent(next);
          onSearch(next);
        }
      }}
    >
      <label htmlFor={id} className="sr-only">
        {label}
      </label>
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
      <input
        id={id}
        data-testid={id}
        type="search"
        enterKeyHint="search"
        autoComplete="off"
        placeholder={placeholder}
        value={text}
        onChange={(event) => {
          setText(event.target.value);
        }}
        className="h-11 w-full rounded-field border border-line-strong bg-surface pr-3 pl-10 text-base text-ink placeholder:text-faint focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand"
      />
    </form>
  );
}
