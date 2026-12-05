"use client";

import { useTranslations } from "next-intl";
import { useEffect, useLayoutEffect, useRef, type ReactNode } from "react";
import { cn } from "@/lib/utils";
import { clampIndex, indexFromScroll, keyTarget, scrollForIndex } from "../utils/ticket-pager";

/** Quiet time after the last scroll event before the position counts as settled. */
const SETTLE_MS = 150;

// Arrow keys already mean something inside these widgets.
const OWN_ARROWS =
  'input, textarea, select, [contenteditable="true"], [role="menu"], [role="listbox"], [role="radiogroup"], [role="tablist"], [role="slider"]';

export interface TicketSlide {
  key: string;
  label: string;
  content: ReactNode;
}

function Chevron({ next }: { next: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-5"
    >
      <path d={next ? "M9 6l6 6-6 6" : "M15 18l-6-6 6-6"} />
    </svg>
  );
}

const PAGER_BUTTON =
  "flex size-touch flex-none items-center justify-center rounded-full border border-divider bg-surface text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:bg-subtle disabled:text-line-strong";

/**
 * One ticket at a time (E3). Swipe is native horizontal scrolling with
 * mandatory snap; the buttons, the arrow keys and `index` from outside (the
 * desktop list) scroll to a ticket, and scrolling reports the ticket it
 * settles on, so the counter always matches what is on screen.
 */
export function TicketPager({
  slides,
  index,
  onIndexChange,
}: {
  slides: TicketSlide[];
  index: number;
  onIndexChange: (index: number) => void;
}) {
  const t = useTranslations("ticket");
  const count = slides.length;
  const scrollerRef = useRef<HTMLDivElement>(null);
  // The ticket the scroll position stands for: set by a swipe, or the target
  // of a scroll this component started.
  const scrollIndex = useRef(index);
  const positioned = useRef(false);
  // While a scroll we started runs, its in-between positions are not a choice.
  const programmatic = useRef(false);
  const settleTimer = useRef<number | undefined>(undefined);

  const readIndex = (): number | null => {
    const el = scrollerRef.current;
    return el ? indexFromScroll(el.scrollLeft, el.scrollWidth - el.clientWidth, count) : null;
  };
  const report = (i: number | null) => {
    if (i === null || i === scrollIndex.current) return;
    scrollIndex.current = i;
    onIndexChange(i);
  };
  const armSettle = () => {
    window.clearTimeout(settleTimer.current);
    settleTimer.current = window.setTimeout(() => {
      programmatic.current = false;
      report(readIndex());
    }, SETTLE_MS);
  };
  const onScroll = () => {
    if (!programmatic.current) report(readIndex());
    armSettle();
  };

  useEffect(
    () => () => {
      window.clearTimeout(settleTimer.current);
    },
    [],
  );

  // Bring `index` into view unless the scroll position already reported it.
  // The first time it jumps there; later it glides (unless reduced motion).
  useLayoutEffect(() => {
    const el = scrollerRef.current;
    if (!el || (positioned.current && index === scrollIndex.current)) return;
    const smooth =
      positioned.current && !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    scrollIndex.current = index;
    programmatic.current = positioned.current;
    positioned.current = true;
    el.scrollTo({
      left: scrollForIndex(index, el.scrollWidth - el.clientWidth, count),
      behavior: smooth ? "smooth" : "instant",
    });
    armSettle();
  }, [index, count]); // armSettle only touches refs and the latest render's callbacks.

  // Arrow keys move between tickets anywhere on the page, except inside a
  // widget that uses them itself or with a modifier (Alt+← is "back").
  useEffect(() => {
    if (count <= 1) return;
    const onKeyDown = (e: KeyboardEvent) => {
      // Null at either end: the key is not swallowed when nothing moves.
      const next = keyTarget(e.key, index, count);
      if (next === null || e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) {
        return;
      }
      if (e.target instanceof Element && e.target.closest(OWN_ARROWS)) return;
      e.preventDefault();
      onIndexChange(next);
    };
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [index, count, onIndexChange]);

  return (
    <section
      aria-roledescription="carousel"
      aria-label={t("title")}
      data-testid="ticket-pager"
      className="flex flex-col gap-3.5"
    >
      {/* Bleeds into the page padding so the card's shadow is not clipped;
          the gap keeps the next card out of the gutter. */}
      <div
        ref={scrollerRef}
        onScroll={onScroll}
        className="relative -mx-5 -mt-2 -mb-8 flex snap-x snap-mandatory items-start gap-10 overflow-x-auto overscroll-x-contain px-5 pt-2 pb-8 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      >
        {slides.map((slide, i) => (
          <div
            key={slide.key}
            role="group"
            aria-roledescription="slide"
            aria-label={slide.label}
            inert={i !== index}
            className="w-full flex-none snap-center snap-always"
          >
            {slide.content}
          </div>
        ))}
      </div>
      {count > 1 ? (
        <div className="relative flex items-center justify-between gap-3">
          <button
            type="button"
            aria-label={t("prev")}
            data-testid="ticket-prev"
            disabled={index === 0}
            onClick={() => {
              onIndexChange(clampIndex(index - 1, count));
            }}
            className={PAGER_BUTTON}
          >
            <Chevron next={false} />
          </button>
          <div className="flex min-w-0 flex-col items-center gap-1.5">
            <span aria-hidden="true" className="flex flex-wrap justify-center gap-1.5">
              {slides.map((slide, i) => (
                <i
                  key={slide.key}
                  className={cn(
                    "block h-2 rounded-full transition-[width] motion-reduce:transition-none",
                    i === index ? "w-[1.375rem] bg-brand" : "w-2 bg-divider",
                  )}
                />
              ))}
            </span>
            <span
              aria-live="polite"
              data-testid="ticket-counter"
              className="text-caption font-medium text-muted tabular-nums"
            >
              {t("counter", { index: index + 1, count })}
            </span>
          </div>
          <button
            type="button"
            aria-label={t("next")}
            data-testid="ticket-next"
            disabled={index === count - 1}
            onClick={() => {
              onIndexChange(clampIndex(index + 1, count));
            }}
            className={PAGER_BUTTON}
          >
            <Chevron next />
          </button>
        </div>
      ) : null}
    </section>
  );
}
