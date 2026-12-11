"use client";

import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { CalendarIcon, DatePicker } from "@/components/date-picker";
import { formatDayWithYear, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { DateRange, RangePreset } from "../types";
import { dashboardHref } from "../utils/links";
import { presetRange } from "../utils/range";

const PRESETS: readonly RangePreset[] = ["today", "next7", "custom"];

const TRIGGER =
  "flex h-10 min-w-0 max-lg:min-h-touch flex-1 items-center gap-2 rounded-field border border-line-strong bg-surface px-3 text-left text-sm whitespace-nowrap tabular-nums focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand aria-expanded:border-brand";

/**
 * The two calendars of a custom range. Like the booking list's travel dates,
 * the end cannot be before the start, and a start after the end clears the
 * end; the dashboard moves only once both are set. Keyed by the URL range, so
 * a navigation resets the draft.
 */
function CustomRange({
  range,
  today,
  onPick,
}: {
  range: DateRange;
  today: string;
  onPick: (range: DateRange) => void;
}) {
  const t = useTranslations("dashboard.range");
  const locale = useLocale() as Locale;
  const labelId = useId();
  const [draft, setDraft] = useState<{ from: string; to: string | null }>(range);
  const labels = {
    dialog: t("date.pick"),
    prevMonth: t("date.prevMonth"),
    nextMonth: t("date.nextMonth"),
    today: t("date.today"),
  };

  return (
    <div role="group" aria-labelledby={labelId} className="flex items-center gap-2">
      <span id={labelId} className="sr-only">
        {t("customLabel")}
      </span>
      <DatePicker
        data-testid="dashboard-range-from"
        value={draft.from}
        today={today}
        locale={locale}
        labels={labels}
        onChange={(day) => {
          const to = draft.to !== null && day > draft.to ? null : draft.to;
          setDraft({ from: day, to });
          if (to !== null) onPick({ from: day, to });
        }}
        wrapperClassName="flex min-w-0 flex-1"
        triggerClassName={TRIGGER}
      >
        <CalendarIcon />
        <span className="truncate">
          <span className="sr-only">{t("from")}: </span>
          {formatDayWithYear(draft.from, locale)}
        </span>
      </DatePicker>
      <span aria-hidden="true" className="text-muted">
        –
      </span>
      <DatePicker
        data-testid="dashboard-range-to"
        value={draft.to ?? draft.from}
        min={draft.from}
        today={today}
        locale={locale}
        labels={labels}
        onChange={(day) => {
          setDraft({ from: draft.from, to: day });
          onPick({ from: draft.from, to: day });
        }}
        wrapperClassName="flex min-w-0 flex-1"
        triggerClassName={TRIGGER}
      >
        <CalendarIcon />
        {draft.to === null ? (
          <span className="truncate text-faint">{t("pickTo")}</span>
        ) : (
          <span className="truncate">
            <span className="sr-only">{t("to")}: </span>
            {formatDayWithYear(draft.to, locale)}
          </span>
        )}
      </DatePicker>
    </div>
  );
}

/**
 * วันนี้ / 7 วันข้างหน้า / กำหนดเอง. The URL is the state: a preset navigates
 * at once; กำหนดเอง opens two calendars and stays open until a preset is
 * picked. The active choice carries `aria-pressed="true"`.
 */
export function RangeControl({
  range,
  preset,
  today,
}: {
  range: DateRange;
  preset: RangePreset;
  today: string;
}) {
  const t = useTranslations("dashboard.range");
  const router = useRouter();
  // Only "custom" outlives a navigation: it is a mode, the presets are the URL.
  const [customOpen, setCustomOpen] = useState(false);
  const active: RangePreset = customOpen ? "custom" : preset;
  const go = (next: DateRange) => {
    router.push(dashboardHref(next, today), { scroll: false });
  };

  return (
    <div className="flex flex-col gap-2 max-lg:w-full lg:items-end">
      <div role="group" aria-label={t("label")} className="flex gap-1 rounded-xl bg-line p-1">
        {PRESETS.map((p) => (
          <button
            key={p}
            type="button"
            aria-pressed={active === p}
            data-testid={`dashboard-range-${p}`}
            onClick={() => {
              if (p === "custom") {
                setCustomOpen(true);
                return;
              }
              setCustomOpen(false);
              go(presetRange(p, today));
            }}
            className={cn(
              "flex min-h-10 max-lg:min-h-touch flex-1 items-center justify-center rounded-[9px] px-3.5 text-sm font-semibold whitespace-nowrap focus-visible:outline-2 focus-visible:outline-brand lg:min-h-8.5 lg:flex-none",
              active === p ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
            )}
          >
            {t(p)}
          </button>
        ))}
      </div>
      {active === "custom" ? (
        <div className="w-full lg:w-80">
          <CustomRange key={`${range.from}:${range.to}`} range={range} today={today} onPick={go} />
        </div>
      ) : null}
    </div>
  );
}
