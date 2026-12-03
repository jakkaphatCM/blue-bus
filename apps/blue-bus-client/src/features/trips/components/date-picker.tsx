"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState, type KeyboardEvent, type RefObject } from "react";
import { addDays, formatLongDate, formatMonthYear, type TimeLocale } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import {
  addMonths,
  dayOfWeek,
  isBeforeToday,
  monthGrid,
  monthOf,
  shiftMonth,
} from "../utils/calendar";

const WEEKDAYS = ["sun", "mon", "tue", "wed", "thu", "fri", "sat"] as const;

export interface DatePickerProps {
  /** Selected `YYYY-MM-DD`, or anything else when none is valid. */
  value: string | null;
  /** Bangkok today: the earliest selectable day. */
  today: string;
  locale: TimeLocale;
  onSelect: (dateKey: string) => void;
  /** Receives the day that should take focus when the picker opens. */
  focusRef: RefObject<HTMLButtonElement | null>;
}

const NAV =
  "flex size-touch items-center justify-center rounded-full text-ink hover:bg-page focus-visible:outline-2 focus-visible:outline-brand disabled:text-line-strong disabled:hover:bg-transparent";

/** Month calendar with the date-grid keyboard pattern. Weeks start on Sunday. */
export function DatePicker({ value, today, locale, onSelect, focusRef }: DatePickerProps) {
  const t = useTranslations("search.datePicker");
  const titleId = useId();
  const todayHintId = useId();
  const start = value && !isBeforeToday(value, today) ? value : today;
  const [focusKey, setFocusKey] = useState(start);
  const [month, setMonth] = useState(monthOf(start));
  // Set by keyboard moves, so the effect moves DOM focus to the new day.
  const keyboardMove = useRef(false);

  useEffect(() => {
    if (!keyboardMove.current) return;
    keyboardMove.current = false;
    focusRef.current?.focus();
  }, [focusKey, focusRef]);

  const clamp = (key: string) => (isBeforeToday(key, today) ? today : key);

  const moveTo = (key: string) => {
    const next = clamp(key);
    // Clamped onto the same day (ArrowLeft on today): focus stays put, and a
    // leftover flag would pull focus off the next month-button click.
    if (next === focusKey) return;
    keyboardMove.current = true;
    setFocusKey(next);
    setMonth(monthOf(next));
  };

  const showMonth = (n: 1 | -1) => {
    const next = addMonths(month, n);
    keyboardMove.current = false;
    setMonth(next);
    // Keep a tabbable day in view without moving focus off the button.
    setFocusKey(clamp(shiftMonth(focusKey, n)));
  };

  const onDayKeyDown = (event: KeyboardEvent<HTMLButtonElement>, key: string) => {
    const moves: Record<string, () => string> = {
      ArrowLeft: () => addDays(key, -1),
      ArrowRight: () => addDays(key, 1),
      ArrowUp: () => addDays(key, -7),
      ArrowDown: () => addDays(key, 7),
      PageUp: () => shiftMonth(key, -1),
      PageDown: () => shiftMonth(key, 1),
      Home: () => addDays(key, -dayOfWeek(key)),
      End: () => addDays(key, 6 - dayOfWeek(key)),
    };
    const move = moves[event.key];
    if (!move) return;
    event.preventDefault();
    moveTo(move());
  };

  const atFirstMonth = month <= monthOf(today);

  return (
    <div className="flex flex-col px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:px-4 lg:pt-3 lg:pb-2">
      <div className="flex items-center justify-between">
        <button
          type="button"
          aria-label={t("prev")}
          data-testid="calendar-prev"
          disabled={atFirstMonth}
          onClick={() => {
            showMonth(-1);
          }}
          className={NAV}
        >
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.25"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M15 6l-6 6 6 6" />
          </svg>
        </button>
        <h3 id={titleId} aria-live="polite" className="text-base font-bold text-ink">
          {formatMonthYear(month, locale)}
        </h3>
        <button
          type="button"
          aria-label={t("next")}
          data-testid="calendar-next"
          onClick={() => {
            showMonth(1);
          }}
          className={NAV}
        >
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.25"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M9 6l6 6-6 6" />
          </svg>
        </button>
      </div>

      <span id={todayHintId} className="sr-only">
        {t("today")}
      </span>
      <table aria-labelledby={titleId} className="mt-1 w-full table-fixed border-collapse">
        <thead>
          <tr>
            {WEEKDAYS.map((day) => (
              <th key={day} scope="col" className="h-8 text-xs font-medium text-faint">
                {t(`weekdays.${day}`)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {monthGrid(month).map((week, row) => (
            <tr key={week.find((d) => d !== null) ?? row}>
              {week.map((key, col) => {
                if (!key) return <td key={`blank-${String(col)}`} className="p-0" />;
                const past = isBeforeToday(key, today);
                const selected = key === value;
                const isToday = key === today;
                const focusable = key === focusKey;
                return (
                  <td key={key} className="p-0 py-0.5 text-center">
                    <button
                      ref={focusable ? focusRef : undefined}
                      type="button"
                      tabIndex={focusable ? 0 : -1}
                      disabled={past}
                      aria-label={formatLongDate(key, locale)}
                      aria-pressed={selected}
                      aria-current={isToday ? "date" : undefined}
                      aria-describedby={isToday ? todayHintId : undefined}
                      data-testid={`calendar-day-${key}`}
                      onKeyDown={(e) => {
                        onDayKeyDown(e, key);
                      }}
                      onClick={() => {
                        onSelect(key);
                      }}
                      className={cn(
                        "relative mx-auto flex size-11 items-center justify-center rounded-full text-[15px] tabular-nums transition-colors focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand",
                        "disabled:cursor-not-allowed disabled:text-line-strong",
                        selected
                          ? "bg-brand font-semibold text-brand-foreground"
                          : "text-ink enabled:hover:bg-brand-subtle enabled:hover:text-brand-subtle-foreground",
                        isToday && !selected && "font-semibold text-brand",
                        isToday &&
                          "after:absolute after:bottom-1.5 after:size-1 after:rounded-full after:content-['']",
                        isToday && (selected ? "after:bg-brand-foreground" : "after:bg-brand"),
                      )}
                    >
                      {Number(key.slice(8))}
                    </button>
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>

      <div className="mt-1 flex items-center justify-between border-t border-line pt-1">
        <button
          type="button"
          data-testid="calendar-today"
          onClick={() => {
            onSelect(today);
          }}
          className="-ml-2 flex min-h-touch items-center rounded-field px-3 text-sm font-semibold text-brand hover:bg-brand-subtle focus-visible:outline-2 focus-visible:outline-brand"
        >
          {t("today")}
        </button>
      </div>
    </div>
  );
}
