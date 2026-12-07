import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { BusSlot } from "../types";
import { arrivalOf, timelineSegments } from "../utils/timetable";

const WEEK = [1, 2, 3, 4, 5, 6, 7] as const;
const DAY = 1440;
const TICKS = [0, 6, 12, 18, 24] as const;

type TimelineSlot = Pick<BusSlot, "departureTime" | "durationMinutes" | "weekdays" | "active">;

interface Bar {
  start: number;
  end: number;
  active: boolean;
  /** What the day's aria-label says about this bar. */
  time: string;
  spill: boolean;
}

/** A switched-off slot is hatched, not filled. Theme variables only. */
const HATCH = {
  backgroundImage:
    "repeating-linear-gradient(45deg, var(--color-divider) 0 3px, var(--color-surface-muted) 3px 6px)",
} as const;
/** A faint line every 6 hours. */
const GRID = {
  backgroundImage:
    "repeating-linear-gradient(to right, transparent 0 calc(25% - 1px), var(--color-line) calc(25% - 1px) 25%)",
} as const;

function pct(minutes: number): string {
  return `${((minutes / DAY) * 100).toFixed(3)}%`;
}

/**
 * Mon to Sun, 0 to 24 h (T10/T11). An overnight run continues at the start of
 * the next day, Sunday into Monday; switched-off slots are hatched. The bars
 * are decorative: each day's track is one image whose label lists that day's
 * slot times.
 */
export function BusTimeline({ slots, plate }: { slots: TimelineSlot[]; plate: string }) {
  const t = useTranslations("trips.schedules.buses.timeline");
  const tDay = useTranslations("trips.weekdays");

  const byDay = new Map<number, Bar[]>();
  for (const slot of slots) {
    const arrival = arrivalOf(slot.departureTime, slot.durationMinutes).time;
    for (const seg of timelineSegments(slot.departureTime, slot.durationMinutes, slot.weekdays)) {
      const time = seg.spill ? t("spill", { time: arrival }) : slot.departureTime;
      byDay.set(seg.day, [
        ...(byDay.get(seg.day) ?? []),
        { start: seg.start, end: seg.end, active: slot.active, time, spill: seg.spill },
      ]);
    }
  }

  const label = (day: number): string => {
    const bars = [...(byDay.get(day) ?? [])].sort((a, b) => a.start - b.start);
    const name = tDay(`short.${String(day)}`);
    if (bars.length === 0) return t("empty", { day: name });
    const times = bars.map((b) => (b.active || b.spill ? b.time : t("off", { time: b.time })));
    return t("day", { day: name, times: times.join(", ") });
  };

  return (
    <div role="group" aria-label={t("label", { plate })} className="flex flex-col gap-0.75">
      <div aria-hidden="true" className="relative ml-8 h-4 text-[11px] text-faint tabular-nums">
        {TICKS.map((h, i) => (
          <span
            key={h}
            className={cn(
              "absolute top-0",
              i === 0 ? "" : i === TICKS.length - 1 ? "-translate-x-full" : "-translate-x-1/2",
            )}
            style={{ left: `${String((h / 24) * 100)}%` }}
          >
            {h}
          </span>
        ))}
      </div>
      {WEEK.map((day) => (
        <div key={day} className="flex items-center gap-2">
          <span
            aria-hidden="true"
            className="w-6 flex-none text-right text-[11px] font-semibold text-muted"
          >
            {tDay(`chip.${String(day)}`)}
          </span>
          <div
            role="img"
            aria-label={label(day)}
            data-testid={`timeline-day-${String(day)}`}
            className="relative h-3 min-w-0 flex-1 rounded-sm bg-surface-sunken"
            style={GRID}
          >
            {(byDay.get(day) ?? []).map((bar, i) => (
              <i
                key={`${String(bar.start)}-${String(i)}`}
                data-active={bar.active}
                className={cn(
                  "absolute inset-y-0 rounded-[3px]",
                  bar.active ? "bg-brand" : "border border-divider",
                )}
                style={{
                  left: pct(bar.start),
                  width: pct(bar.end - bar.start),
                  ...(bar.active ? null : HATCH),
                }}
              />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
