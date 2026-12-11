"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import { normalizeSearch } from "../utils/filters";
import { searchOnUrlChange, type SearchState } from "../utils/overlap";

/** A typed search applies after this pause, or at once on Enter. */
export const SEARCH_DEBOUNCE_MS = 400;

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
 * typed applies after 400 ms or on Enter. Text typed while a sent search is
 * still on its way stays (and is searched next); a change of the URL from
 * elsewhere (clearing everything, back/forward) replaces it.
 */
export function SearchBox({ value, onSearch, className }: SearchBoxProps) {
  const t = useTranslations("bookings.filters");
  const [state, setState] = useState<SearchState>({ text: value, sent: [] });
  const [applied, setApplied] = useState(value);
  if (applied !== value) {
    // The URL moved: keep what was typed if this box sent it, else show the URL.
    setApplied(value);
    setState((s) => searchOnUrlChange(s, value));
  }
  const { text } = state;
  const onSearchRef = useRef(onSearch);
  useEffect(() => {
    onSearchRef.current = onSearch;
  });
  const send = (next: string) => {
    setState((s) => ({ ...s, sent: [...s.sent, next] }));
    onSearchRef.current(next);
  };
  const sendRef = useRef(send);
  useEffect(() => {
    sendRef.current = send;
  });

  // The pending debounce: Enter clears it, so the same search is not sent
  // again when it fires before the URL caught up.
  const timerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  useEffect(() => {
    const next = normalizeSearch(text);
    if (next === value) return;
    const timer = setTimeout(() => {
      sendRef.current(next);
    }, SEARCH_DEBOUNCE_MS);
    timerRef.current = timer;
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
        clearTimeout(timerRef.current);
        const next = normalizeSearch(text);
        if (next !== value) send(next);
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
            const typed = event.target.value;
            setState((s) => ({ ...s, text: typed }));
          }}
          className="h-11 w-full rounded-field border border-line-strong bg-surface pr-3 pl-10 text-base text-ink placeholder:text-faint focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand lg:text-sm"
        />
      </div>
    </form>
  );
}
