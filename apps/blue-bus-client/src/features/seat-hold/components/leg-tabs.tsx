"use client";

import { useTranslations } from "next-intl";
import { useRef, type KeyboardEvent } from "react";
import { cn } from "@/lib/utils";

/**
 * One leg's tab: "ขาไป · 2 ที่" over its date and time and its seats. A
 * finished tab shows only its seats on mobile (R9); desktop keeps all (R10).
 */
export interface LegTab {
  label: string;
  /** The leg's departure day and time; empty until its map loads. */
  when: string;
  /** The picked seats, comma-separated; empty when none. */
  seats: string;
  /** The leg has all its seats: a tick, in green. */
  done: boolean;
  /** A seat on this (hidden) leg was taken meanwhile. */
  flagged: boolean;
}

/** The DOM id of leg `i`'s tab; one tablist per page, so fixed ids. */
export function legTabId(i: number): string {
  return `seat-leg-tab-${String(i)}`;
}

/** The DOM id of leg `i`'s panel. */
export function legPanelId(i: number): string {
  return `seat-leg-panel-${String(i)}`;
}

export interface LegTabsProps {
  active: number;
  tabs: LegTab[];
  onSelect: (i: number) => void;
  className?: string;
}

/**
 * "ขาไป | ขากลับ" on a round trip's seat page: a tablist with automatic
 * activation. Arrow keys, Home and End move between the legs; only the
 * active tab is in the tab order.
 */
export function LegTabs({ active, tabs, onSelect, className }: LegTabsProps) {
  const t = useTranslations("seats.round");
  const refs = useRef<(HTMLButtonElement | null)[]>([]);

  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    const last = tabs.length - 1;
    let next: number | null = null;
    if (event.key === "ArrowRight") next = active >= last ? 0 : active + 1;
    else if (event.key === "ArrowLeft") next = active <= 0 ? last : active - 1;
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = last;
    if (next === null) return;
    event.preventDefault();
    onSelect(next);
    refs.current[next]?.focus();
  };

  return (
    <div
      role="tablist"
      aria-label={t("tabsLabel")}
      className={cn("flex gap-1 rounded-field border border-line bg-surface p-1", className)}
    >
      {tabs.map((tab, i) => {
        const selected = i === active;
        return (
          <button
            key={legTabId(i)}
            ref={(el) => {
              refs.current[i] = el;
            }}
            type="button"
            role="tab"
            id={legTabId(i)}
            data-testid={`leg-tab-${String(i)}`}
            aria-selected={selected}
            aria-controls={legPanelId(i)}
            tabIndex={selected ? 0 : -1}
            onClick={() => {
              onSelect(i);
            }}
            onKeyDown={onKeyDown}
            className={cn(
              "flex min-w-0 flex-1 flex-col items-start rounded-lg px-2.5 py-1.5 text-left text-sm text-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
              selected && "bg-brand-subtle font-semibold text-brand-subtle-foreground",
              !selected && tab.done && "font-semibold text-success-foreground",
            )}
          >
            <span className="flex max-w-full items-center gap-1.5">
              <span className="truncate">
                {tab.done ? <span aria-hidden="true">✓ </span> : null}
                {tab.label}
              </span>
              {tab.flagged ? (
                <>
                  <span
                    aria-hidden="true"
                    className="size-2 flex-none rounded-full bg-warn-strong"
                  />
                  <span className="sr-only">{t("flagged")}</span>
                </>
              ) : null}
            </span>
            <span
              data-testid="leg-tab-detail"
              className="max-w-full text-caption font-normal break-words text-muted"
            >
              {tab.when ? (
                <span className={tab.done && tab.seats ? "max-lg:hidden" : undefined}>
                  {tab.when}
                  {tab.seats ? " · " : ""}
                </span>
              ) : null}
              {tab.seats}
            </span>
          </button>
        );
      })}
    </div>
  );
}
