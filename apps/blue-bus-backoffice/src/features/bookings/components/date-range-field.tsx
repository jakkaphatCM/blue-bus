"use client";

import { useLocale, useTranslations } from "next-intl";
import { CalendarIcon, DatePicker } from "@/components/date-picker";
import { formatDayWithYear, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";

export interface DateRangeFieldProps {
  /** YYYY-MM-DD, inclusive; null is open-ended. */
  from: string | null;
  to: string | null;
  today: string;
  onChange: (range: { from: string | null; to: string | null }) => void;
  /** The visible label of the field, for the triggers' names. */
  labelId: string;
  /** "bar": one bordered box (L1); "sheet": two boxes side by side (LF). */
  layout: "bar" | "sheet";
  testIdPrefix: string;
}

function ClearIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      aria-hidden="true"
      className="size-3.5"
    >
      <path d="M6 6l12 12M18 6 6 18" />
    </svg>
  );
}

/**
 * The travel-date range (Asia/Bangkok departure day): two calendars, each
 * clearable. The end cannot be before the start; a start after the end
 * clears the end.
 */
export function DateRangeField({
  from,
  to,
  today,
  onChange,
  labelId,
  layout,
  testIdPrefix,
}: DateRangeFieldProps) {
  const t = useTranslations("bookings.filters");
  const locale = useLocale() as Locale;
  const labels = {
    dialog: t("date.pick"),
    prevMonth: t("date.prevMonth"),
    nextMonth: t("date.nextMonth"),
    today: t("date.today"),
  };
  const box =
    "flex h-11 items-center rounded-field border border-line-strong bg-surface focus-within:border-brand";
  const trigger =
    "flex h-full min-w-0 flex-1 items-center gap-2 px-3 text-left text-sm whitespace-nowrap tabular-nums focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand aria-expanded:bg-brand-subtle/60";

  const end = (kind: "from" | "to") => {
    const value = kind === "from" ? from : to;
    const placeholder = kind === "from" ? t("from") : t("to");
    return (
      <div className="flex min-w-0 flex-1 items-center self-stretch">
        <DatePicker
          data-testid={`${testIdPrefix}-${kind}`}
          value={value ?? (kind === "to" ? (from ?? today) : today)}
          min={kind === "to" ? (from ?? undefined) : undefined}
          today={today}
          locale={locale}
          labels={labels}
          onChange={(day) => {
            if (kind === "from") onChange({ from: day, to: to !== null && day > to ? null : to });
            else onChange({ from, to: day });
          }}
          wrapperClassName="flex min-w-0 flex-1 self-stretch"
          triggerClassName={trigger}
        >
          <CalendarIcon />
          {value === null ? (
            <span className="truncate text-faint">{placeholder}</span>
          ) : (
            <span className="truncate">
              <span className="sr-only">{placeholder}: </span>
              {formatDayWithYear(value, locale)}
            </span>
          )}
        </DatePicker>
        {value !== null ? (
          <button
            type="button"
            data-testid={`${testIdPrefix}-${kind}-clear`}
            aria-label={kind === "from" ? t("clearFrom") : t("clearTo")}
            onClick={() => {
              onChange(kind === "from" ? { from: null, to } : { from, to: null });
            }}
            className="flex size-8 flex-none items-center justify-center rounded-full text-muted hover:bg-page hover:text-ink focus-visible:outline-2 focus-visible:outline-brand"
          >
            <ClearIcon />
          </button>
        ) : null}
      </div>
    );
  };

  return (
    <div
      role="group"
      aria-labelledby={labelId}
      className={cn("flex items-center", layout === "bar" ? cn(box, "pr-1 lg:w-80") : "gap-2")}
    >
      {layout === "bar" ? (
        <>
          {end("from")}
          <span aria-hidden="true" className="px-0.5 text-muted">
            –
          </span>
          {end("to")}
        </>
      ) : (
        <>
          <div className={cn(box, "flex-1 pr-1")}>{end("from")}</div>
          <div className={cn(box, "flex-1 pr-1")}>{end("to")}</div>
        </>
      )}
    </div>
  );
}
