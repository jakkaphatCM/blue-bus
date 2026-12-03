"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useMemo, useState, type KeyboardEvent, type RefObject } from "react";
import type { TimeLocale } from "@/lib/bangkok-time";
import { stationLabel, stationName } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { Station } from "@/types/trip";
import { filterStations, sortStations } from "../utils/station-filter";

export interface StationPickerProps {
  kind: "from" | "to";
  stations: Station[];
  locale: TimeLocale;
  /** The station chosen on this side, "" when none. */
  value: string;
  /** The station chosen on the other side: shown, but not selectable. */
  otherValue: string;
  /** Station list failed to load: say so instead of "no match". */
  failed: boolean;
  onSelect: (stationId: string) => void;
  inputRef: RefObject<HTMLInputElement | null>;
}

/**
 * Search box plus station list, as an ARIA combobox and listbox. Rows are
 * sorted by province; each shows the province over the station's own name.
 */
export function StationPicker({
  kind,
  stations,
  locale,
  value,
  otherValue,
  failed,
  onSelect,
  inputRef,
}: StationPickerProps) {
  const t = useTranslations("search");
  const listId = useId();
  const [query, setQuery] = useState("");
  const sorted = useMemo(() => sortStations(stations, locale), [stations, locale]);
  const results = useMemo(() => filterStations(sorted, query), [sorted, query]);
  const enabled = useMemo(() => results.filter((s) => s.id !== otherValue), [results, otherValue]);
  const [active, setActive] = useState<string | null>(
    () => (enabled.find((s) => s.id === value) ?? enabled[0])?.id ?? null,
  );
  const optionId = (stationId: string) => `${listId}-${stationId}`;

  useEffect(() => {
    if (active) document.getElementById(optionId(active))?.scrollIntoView({ block: "nearest" });
  }, [active]);

  const move = (step: 1 | -1) => {
    if (enabled.length === 0) return;
    const at = enabled.findIndex((s) => s.id === active);
    const next = at === -1 ? 0 : Math.min(enabled.length - 1, Math.max(0, at + step));
    setActive(enabled[next]?.id ?? null);
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    switch (event.key) {
      case "ArrowDown":
        event.preventDefault();
        move(1);
        break;
      case "ArrowUp":
        event.preventDefault();
        move(-1);
        break;
      case "Enter":
        // Never submit the search form from the filter box.
        event.preventDefault();
        if (active) onSelect(active);
        break;
    }
  };

  const takenLabel =
    kind === "from" ? t("stationPicker.takenAsTo") : t("stationPicker.takenAsFrom");

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="shrink-0 border-b border-line px-5 pt-2 pb-3 lg:p-3">
        <div className="relative">
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-faint"
          >
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" />
          </svg>
          <input
            ref={inputRef}
            type="text"
            role="combobox"
            aria-expanded="true"
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={active ? optionId(active) : undefined}
            aria-label={t("stationPicker.search")}
            placeholder={t("stationPicker.search")}
            autoComplete="off"
            spellCheck={false}
            value={query}
            onChange={(e) => {
              const next = e.target.value;
              setQuery(next);
              const first = filterStations(sorted, next).find((s) => s.id !== otherValue);
              setActive(first?.id ?? null);
            }}
            onKeyDown={onKeyDown}
            data-testid="station-search"
            className="h-field w-full rounded-field border border-line bg-surface pr-3 pl-10 text-base text-ink placeholder:text-faint focus:border-brand focus:ring-3 focus:ring-brand-subtle focus:outline-none"
          />
        </div>
      </div>
      <div
        id={listId}
        role="listbox"
        // Chrome makes scrollers tabbable; the combobox input owns the keys.
        tabIndex={-1}
        aria-label={t("stationPicker.listLabel")}
        className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-3 pt-2 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:px-2 lg:pb-2"
      >
        {results.map((s) => {
          const selected = s.id === value;
          const taken = s.id === otherValue;
          return (
            // Keyboard use goes through the combobox input (aria-activedescendant).
            // eslint-disable-next-line jsx-a11y/click-events-have-key-events
            <div
              key={s.id}
              id={optionId(s.id)}
              role="option"
              aria-selected={selected}
              aria-disabled={taken || undefined}
              tabIndex={-1}
              data-testid={`station-option-${s.id}`}
              onMouseDown={(e) => {
                // Keep focus in the search box.
                e.preventDefault();
              }}
              onMouseMove={() => {
                if (!taken && active !== s.id) setActive(s.id);
              }}
              onClick={() => {
                if (!taken) onSelect(s.id);
              }}
              aria-label={
                taken ? `${stationLabel(s, locale)}, ${takenLabel}` : stationLabel(s, locale)
              }
              className={cn(
                "flex min-h-13 items-center gap-3 rounded-field px-3 py-2",
                taken ? "cursor-not-allowed" : "cursor-pointer",
                selected
                  ? "bg-brand-subtle text-brand-subtle-foreground"
                  : s.id === active && "bg-page",
                selected &&
                  s.id === active &&
                  "outline-1 -outline-offset-1 outline-brand-subtle-border",
              )}
            >
              <span
                aria-hidden="true"
                className={cn(
                  "flex size-9 shrink-0 items-center justify-center rounded-full",
                  selected
                    ? "bg-surface text-brand"
                    : s.id === active
                      ? "bg-surface text-muted"
                      : "bg-page text-faint",
                  taken && "opacity-55",
                )}
              >
                <svg
                  width="18"
                  height="18"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                >
                  <path d="M12 21s-6.5-5.6-6.5-11a6.5 6.5 0 0 1 13 0c0 5.4-6.5 11-6.5 11z" />
                  <circle cx="12" cy="10" r="2.4" />
                </svg>
              </span>
              <span className={cn("flex min-w-0 flex-1 flex-col", taken && "opacity-55")}>
                <span className="truncate text-base leading-snug font-semibold">{s.province}</span>
                <span
                  className={cn(
                    "truncate text-caption leading-snug",
                    selected ? "text-brand-subtle-foreground/80" : "text-muted",
                  )}
                >
                  {stationName(s, locale)}
                </span>
              </span>
              {taken ? (
                <span className="shrink-0 rounded-full bg-neutral-subtle px-2 py-0.5 text-xs text-faint">
                  {takenLabel}
                </span>
              ) : null}
              {selected ? (
                <svg
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  aria-hidden="true"
                  className="shrink-0 text-brand"
                >
                  <path d="M5 12.5l4.5 4.5L19 7.5" />
                </svg>
              ) : null}
            </div>
          );
        })}
      </div>
      {results.length === 0 ? (
        <p
          role="status"
          data-testid="station-empty"
          className="px-5 pt-4 pb-8 text-center text-sm text-muted"
        >
          {failed && query === "" ? t("stationsError") : t("stationPicker.empty")}
        </p>
      ) : null}
    </div>
  );
}
