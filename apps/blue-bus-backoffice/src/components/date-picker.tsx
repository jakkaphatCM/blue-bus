"use client";

import {
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import type { Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import {
  addDays,
  addMonths,
  monthGrid,
  parseDay,
  sameMonth,
  weekdayMonFirst,
} from "./calendar-math";
import { useAnchoredPopover } from "./use-anchored-popover";

export interface DatePickerLabels {
  /** The calendar's accessible name, e.g. "เลือกวันที่". */
  dialog: string;
  prevMonth: string;
  nextMonth: string;
  /** The footer button that picks today. */
  today: string;
}

export interface DatePickerProps {
  /** Id of the trigger, for a `<label htmlFor>`. */
  id?: string;
  /** YYYY-MM-DD, the chosen day. */
  value: string;
  /** YYYY-MM-DD: earlier days show but cannot be picked. */
  min?: string;
  /** YYYY-MM-DD, marked in the grid and picked by the footer button. */
  today: string;
  onChange: (day: string) => void;
  locale: Locale;
  labels: DatePickerLabels;
  /** What the trigger shows (the formatted day); the caller styles it. */
  children: ReactNode;
  triggerClassName?: string;
  wrapperClassName?: string;
  /** On the trigger; the calendar gets `-calendar`, each day `-day-YYYY-MM-DD`. */
  "data-testid"?: string;
}

/** A Monday that the weekday headings are formatted from (1 Jan 2024). */
const A_MONDAY = "2024-01-01";
/** Thai Intl "short" weekdays are whole words ("จันทร์"); the columns take the timetable's abbreviations. */
const TH_WEEKDAYS = ["จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส.", "อา."];

const intlLocale = (locale: Locale) => (locale === "th" ? "th-TH" : "en-GB");
const fmt = (locale: Locale, options: Intl.DateTimeFormatOptions, day: string) =>
  new Intl.DateTimeFormat(intlLocale(locale), { ...options, timeZone: "UTC" }).format(
    parseDay(day) ?? undefined,
  );

/** The calendar glyph a trigger can lead with. */
export function CalendarIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={cn("size-4 flex-none text-brand", className)}
    >
      <rect x="3" y="5" width="18" height="16" rx="2" />
      <path d="M3 10h18M8 3v4M16 3v4" />
    </svg>
  );
}

function Chevron({ kind }: { kind: "prev" | "next" }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-5"
    >
      <path d={kind === "prev" ? "M15 5l-7 7 7 7" : "M9 5l7 7-7 7"} />
    </svg>
  );
}

/**
 * A button that opens a month calendar (a non-modal dialog in the top layer)
 * for picking one day. Monday-first weeks, the Buddhist year in Thai, today
 * outlined, the chosen day filled. Focus moves to the chosen day; arrows move
 * a day or a week, Home/End to the week's ends, PageUp/PageDown a month
 * (with Shift a year), Enter picks, Esc closes back to the trigger.
 */
export function DatePicker({
  id,
  value,
  min,
  today,
  onChange,
  locale,
  labels,
  children,
  triggerClassName,
  wrapperClassName,
  "data-testid": testId,
}: DatePickerProps) {
  const dialogId = useId();
  const titleId = useId();
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popRef = useRef<HTMLDivElement>(null);
  const wantFocus = useRef(false);
  const [open, setOpen] = useState(false);
  const [focusDay, setFocusDay] = useState(value);

  const close = useCallback((refocus = false) => {
    setOpen(false);
    if (refocus) triggerRef.current?.focus();
  }, []);
  const closeQuietly = useCallback(() => {
    close();
  }, [close]);
  useAnchoredPopover({
    open,
    anchorRef: triggerRef,
    popoverRef: popRef,
    rootRef,
    onClose: closeQuietly,
  });

  // Esc from inside closes the calendar back to its trigger. Capture phase, and
  // preventDefault, so a dialog the picker sits in does not close as well.
  useEffect(() => {
    if (!open) return;
    const onKey = (e: globalThis.KeyboardEvent) => {
      if (e.key !== "Escape" || !rootRef.current?.contains(document.activeElement)) return;
      e.preventDefault();
      e.stopPropagation();
      close(true);
    };
    // Tabbing out of the calendar closes it.
    const onFocusOut = (e: FocusEvent) => {
      const to = e.relatedTarget;
      if (to instanceof Node && !rootRef.current?.contains(to)) close();
    };
    const pop = popRef.current;
    document.addEventListener("keydown", onKey, true);
    pop?.addEventListener("focusout", onFocusOut);
    return () => {
      document.removeEventListener("keydown", onKey, true);
      pop?.removeEventListener("focusout", onFocusOut);
    };
  }, [open, close]);

  // Move focus to the focused day after opening or a keyboard move.
  useEffect(() => {
    if (!open || !wantFocus.current) return;
    wantFocus.current = false;
    popRef.current?.querySelector<HTMLButtonElement>(`[data-day="${focusDay}"]`)?.focus();
  }, [open, focusDay]);

  const show = () => {
    setFocusDay(parseDay(value) ? value : today);
    wantFocus.current = true;
    setOpen(true);
  };
  const beforeMin = (day: string) => min !== undefined && day < min;
  const pick = (day: string) => {
    if (beforeMin(day)) return;
    close(true);
    if (day !== value) onChange(day);
  };
  const moveTo = (day: string) => {
    wantFocus.current = true;
    setFocusDay(day);
  };

  const onDayKey = (e: KeyboardEvent<HTMLButtonElement>, day: string) => {
    const step: Record<string, number> = {
      ArrowLeft: -1,
      ArrowRight: 1,
      ArrowUp: -7,
      ArrowDown: 7,
    };
    const { key } = e;
    let next: string | null = null;
    if (key in step) next = addDays(day, step[key] ?? 0);
    else if (key === "Home") next = addDays(day, -weekdayMonFirst(day));
    else if (key === "End") next = addDays(day, 6 - weekdayMonFirst(day));
    else if (key === "PageUp") next = addMonths(day, e.shiftKey ? -12 : -1);
    else if (key === "PageDown") next = addMonths(day, e.shiftKey ? 12 : 1);
    if (next) {
      e.preventDefault();
      moveTo(next);
    }
  };

  const weekdays = Array.from({ length: 7 }, (_, i) => addDays(A_MONDAY, i));
  const iconButton =
    "inline-flex size-10 items-center justify-center rounded-full text-ink-soft hover:bg-page focus-visible:outline-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:text-disabled disabled:hover:bg-transparent max-md:size-11";

  return (
    <div ref={rootRef} className={cn("relative flex", wrapperClassName)}>
      <button
        ref={triggerRef}
        id={id}
        type="button"
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-controls={open ? dialogId : undefined}
        data-testid={testId}
        onClick={() => {
          if (open) close();
          else show();
        }}
        className={triggerClassName}
      >
        {children}
      </button>
      {open ? (
        <div
          ref={popRef}
          id={dialogId}
          role="dialog"
          aria-label={labels.dialog}
          popover="manual"
          data-testid={testId ? `${testId}-calendar` : undefined}
          className="fixed inset-auto m-0 flex w-max animate-fade-in flex-col gap-2 overflow-y-auto overscroll-contain rounded-card border border-line bg-surface p-3 text-ink shadow-xl"
        >
          <div className="flex items-center gap-1">
            <button
              type="button"
              aria-label={labels.prevMonth}
              data-testid={testId ? `${testId}-prev-month` : undefined}
              // No month left to pick from before `min`.
              disabled={min !== undefined && addDays(`${focusDay.slice(0, 7)}-01`, -1) < min}
              onClick={() => {
                setFocusDay(addMonths(focusDay, -1));
              }}
              className={iconButton}
            >
              <Chevron kind="prev" />
            </button>
            <h2
              id={titleId}
              aria-live="polite"
              className="flex-1 text-center text-base font-semibold"
            >
              {fmt(locale, { month: "long", year: "numeric" }, focusDay)}
            </h2>
            <button
              type="button"
              aria-label={labels.nextMonth}
              data-testid={testId ? `${testId}-next-month` : undefined}
              onClick={() => {
                setFocusDay(addMonths(focusDay, 1));
              }}
              className={iconButton}
            >
              <Chevron kind="next" />
            </button>
          </div>
          <table aria-labelledby={titleId} className="border-separate border-spacing-0.5">
            <thead>
              <tr>
                {weekdays.map((d, i) => (
                  <th
                    key={d}
                    scope="col"
                    abbr={fmt(locale, { weekday: "long" }, d)}
                    className="pb-1 text-xs font-semibold text-faint"
                  >
                    {locale === "th" ? TH_WEEKDAYS[i] : fmt(locale, { weekday: "short" }, d)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {Array.from({ length: 6 }, (_, w) => (
                <tr key={w}>
                  {monthGrid(focusDay)
                    .slice(w * 7, w * 7 + 7)
                    .map((day) => {
                      const isSelected = day === value;
                      const off = beforeMin(day);
                      const isToday = day === today;
                      return (
                        <td key={day} className="p-0">
                          <button
                            type="button"
                            data-day={day}
                            data-testid={testId ? `${testId}-day-${day}` : undefined}
                            tabIndex={day === focusDay ? 0 : -1}
                            aria-label={fmt(locale, { dateStyle: "full" }, day)}
                            aria-pressed={isSelected}
                            aria-current={isToday ? "date" : undefined}
                            aria-disabled={off ? true : undefined}
                            onClick={() => {
                              pick(day);
                            }}
                            onKeyDown={(e) => {
                              onDayKey(e, day);
                            }}
                            className={cn(
                              "flex size-10 items-center justify-center rounded-full text-sm tabular-nums focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand max-md:size-11",
                              sameMonth(day, focusDay) ? "text-ink" : "text-faint",
                              off && "cursor-not-allowed text-disabled line-through decoration-1",
                              isSelected
                                ? "bg-brand font-semibold text-brand-foreground hover:bg-brand-hover"
                                : !off && "hover:bg-brand-subtle",
                              isToday &&
                                !isSelected &&
                                "font-semibold text-brand ring-1 ring-brand ring-inset",
                            )}
                          >
                            {Number(day.slice(8))}
                          </button>
                        </td>
                      );
                    })}
                </tr>
              ))}
            </tbody>
          </table>
          <div className="flex justify-end border-t border-line pt-2">
            <button
              type="button"
              data-testid={testId ? `${testId}-today` : undefined}
              onClick={() => {
                pick(today);
              }}
              className="rounded-lg px-3 py-1.5 text-sm font-semibold text-brand hover:bg-brand-subtle focus-visible:outline-2 focus-visible:outline-brand max-md:min-h-touch"
            >
              {labels.today}
            </button>
          </div>
        </div>
      ) : null}
    </div>
  );
}
