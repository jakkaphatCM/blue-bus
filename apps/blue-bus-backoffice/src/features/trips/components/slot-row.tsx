"use client";

import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { parseApiError } from "@/lib/api-error";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";
import { useUpdateSchedule } from "../api/use-schedules";
import { useScheduleText } from "../hooks/use-schedule-text";
import type { Schedule, SyncReport } from "../types";
import { formatServiceDate, groupGaps } from "../utils/schedule-notes";
import { toggleInput } from "../utils/slot-form";
import { weekdaysLabel, weekdaysPattern } from "../utils/timetable";
import { BusName } from "./bus-name";
import { EditIcon, InfoIcon, TrashIcon, WarnIcon } from "./icons";
import { SwitchTrack } from "./toggle-switch";

const WEEK = [1, 2, 3, 4, 5, 6, 7] as const;

/** จ อ พ พฤ ศ ส อา chips (off days dashed), or one "ทุกวัน" chip. */
export function WeekdayChips({ days, className }: { days: number[]; className?: string }) {
  const t = useTranslations("trips.weekdays");
  const tRoot = useTranslations();
  const all = weekdaysPattern(days).kind === "all";
  const set = new Set(days);
  const chip = "inline-flex h-6.5 items-center justify-center rounded-md text-xs font-semibold";
  return (
    <span className={cn("flex gap-1", className)}>
      <span className="sr-only">{weekdaysLabel(days, tRoot)}</span>
      {all ? (
        <span
          aria-hidden="true"
          className={cn(chip, "bg-brand-subtle px-3 text-brand-subtle-foreground")}
        >
          {t("all")}
        </span>
      ) : (
        WEEK.map((d) => (
          <span
            key={d}
            aria-hidden="true"
            className={cn(
              chip,
              "w-6.5",
              set.has(d)
                ? "bg-brand-subtle text-brand-subtle-foreground"
                : "border border-dashed border-divider bg-surface text-divider",
            )}
          >
            {t(`chip.${String(d)}`)}
          </span>
        ))
      )}
    </span>
  );
}

function NoteLine({ tone, children }: { tone: "warn" | "info"; children: ReactNode }) {
  return (
    <p
      className={cn(
        "flex items-start gap-2 rounded-field border px-3 py-1.75 text-caption leading-normal",
        tone === "warn"
          ? "border-warn-border bg-warn-subtle text-warn-foreground"
          : "border-divider bg-surface-sunken text-ink-soft",
      )}
    >
      {tone === "warn" ? <WarnIcon className="mt-0.5" /> : <InfoIcon className="mt-0.5" />}
      <span>{children}</span>
    </p>
  );
}

/** ⚠ days without a trip (one line per reason) and ⓘ trips kept the old way. */
function SlotNotes({ schedule }: { schedule: Schedule }) {
  const t = useTranslations("trips.schedules");
  const { locale } = useScheduleText();
  const groups = groupGaps(schedule.gaps);
  const outdated = schedule.outdatedTrips;
  if (groups.length === 0 && outdated.length === 0) return null;
  const items = outdated
    .map((o) =>
      t("slot.outdatedItem", {
        // A trip kept with its old time does not run at the slot's time.
        when: o.reasons.includes("time")
          ? formatServiceDate(o.date, locale)
          : `${formatServiceDate(o.date, locale)} ${schedule.departureTime}`,
        reasons: o.reasons.map((r) => t(`outdatedReason.${r}`)).join(", "),
      }),
    )
    .join(", ");
  return (
    <div className="flex flex-col gap-1.5" data-testid={`slot-notes-${schedule.id}`}>
      {groups.map((g) => (
        <NoteLine key={g.reason} tone="warn">
          {t("slot.gaps", {
            count: g.dates.length,
            dates: g.dates.map((d) => formatServiceDate(d, locale)).join(", "),
            reason: t(`gapReason.${g.reason}`),
          })}
        </NoteLine>
      ))}
      {outdated.length > 0 ? (
        <NoteLine tone="info">{t("slot.outdated", { count: outdated.length, items })}</NoteLine>
      ) : null}
    </div>
  );
}

const ICON_BUTTON =
  "inline-flex size-10 flex-none items-center justify-center rounded-field border bg-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:opacity-60 max-md:size-11";

export interface SlotRowProps {
  schedule: Schedule;
  onEdit: () => void;
  /** Switching off asks first (T4), so the row only asks for the dialog. */
  onDisable: () => void;
  onDelete: () => void;
  /** Switching on needs no confirmation; its report goes to the route group. */
  onEnabled: (report: SyncReport) => void;
}

/**
 * One slot (T1 row, T7 card): time with "(+1 วัน)", weekday chips, N รอบ/
 * สัปดาห์, the bus by full plate, price, the on/off switch, edit and delete,
 * then its ⚠/ⓘ lines. An off slot is muted.
 */
export function SlotRow({ schedule, onEdit, onDisable, onDelete, onEnabled }: SlotRowProps) {
  const t = useTranslations("trips.schedules.slot");
  const text = useScheduleText();
  const update = useUpdateSchedule(schedule.id);
  const [error, setError] = useState<string | null>(null);
  // A failed enable's message goes when the slot changes (refetch or edit).
  const [errorFor, setErrorFor] = useState(schedule);
  if (errorFor !== schedule) {
    setErrorFor(schedule);
    setError(null);
  }
  const muted = !schedule.active;
  const time = schedule.departureTime;
  const busy = update.isPending;

  const toggle = async () => {
    if (busy) return;
    if (schedule.active) {
      onDisable();
      return;
    }
    setError(null);
    try {
      const { sync } = await update.mutateAsync(toggleInput(schedule, true));
      onEnabled(sync);
    } catch (raw) {
      setError(text.writeError(parseApiError(raw)));
    }
  };

  const perWeek = t("perWeek", { count: schedule.tripsPerWeek });
  const price = formatCurrency(Number(schedule.price));

  return (
    <li
      data-testid={`slot-${schedule.id}`}
      data-active={schedule.active}
      className={cn(
        "grid gap-2 max-md:rounded-xl max-md:border max-md:border-line max-md:p-3",
        "md:grid-cols-[150px_206px_minmax(0,1fr)_44px_88px] md:items-center md:gap-x-3 md:gap-y-3 md:border-b md:border-line md:px-4 md:py-3 md:last:border-b-0",
        muted && "bg-surface-muted",
      )}
    >
      <span
        className={cn(
          "text-[17px] font-semibold whitespace-nowrap tabular-nums md:row-start-1 md:text-base",
          muted && "text-disabled",
        )}
      >
        {time} → {schedule.arrivalTime}
        {schedule.arrivesNextDay ? (
          <span className="ml-0.5 text-xs font-semibold text-muted md:ml-0 md:block">
            {t("nextDay")}
          </span>
        ) : null}
      </span>
      <span className="flex flex-col gap-1 text-sm md:row-start-1">
        <WeekdayChips days={schedule.weekdays} className={cn(muted && "opacity-50")} />
        <span
          className={cn("whitespace-nowrap text-ink-soft max-md:hidden", muted && "text-disabled")}
        >
          {perWeek}
        </span>
      </span>
      <span
        className={cn(
          "block text-sm leading-normal text-ink-soft tabular-nums md:row-start-1 md:flex md:flex-col md:gap-1 md:text-ink",
          muted && "text-disabled md:text-disabled",
        )}
      >
        {/* Below md one flowing line: "5 รอบ/สัปดาห์ · bus · ฿850.00". */}
        <span className="md:hidden">{perWeek} · </span>
        <BusName bus={schedule.bus} />
        <span className="md:hidden"> · </span>
        <span className="md:font-semibold">{price}</span>
      </span>
      <div className="flex items-center gap-2 border-t border-surface-sunken pt-2 max-md:order-last md:contents">
        <button
          type="button"
          role="switch"
          aria-checked={schedule.active}
          aria-label={t("toggle", { time })}
          aria-busy={busy}
          disabled={busy}
          data-testid={`slot-toggle-${schedule.id}`}
          onClick={() => void toggle()}
          className="flex min-h-touch flex-1 items-center gap-2.5 rounded-field text-sm font-medium focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:opacity-60 md:row-start-1 md:justify-center"
        >
          <SwitchTrack on={schedule.active} />
          <span aria-hidden="true" className="md:hidden">
            {schedule.active ? t("on") : t("off")}
          </span>
        </button>
        <span className="flex gap-2 md:row-start-1 md:justify-end">
          <button
            type="button"
            aria-label={t("edit", { time })}
            data-testid={`slot-edit-${schedule.id}`}
            onClick={onEdit}
            className={cn(ICON_BUTTON, "border-divider text-ink-soft hover:bg-page")}
          >
            <EditIcon />
          </button>
          <button
            type="button"
            aria-label={t("delete", { time })}
            data-testid={`slot-delete-${schedule.id}`}
            onClick={onDelete}
            className={cn(ICON_BUTTON, "border-danger-border text-danger hover:bg-danger-subtle")}
          >
            <TrashIcon />
          </button>
        </span>
      </div>
      {error || schedule.gaps.length > 0 || schedule.outdatedTrips.length > 0 ? (
        <div className="flex flex-col gap-1.5 md:col-span-4 md:col-start-2 md:row-start-2">
          {error ? (
            <p
              role="alert"
              data-testid={`slot-error-${schedule.id}`}
              className="rounded-field border border-danger-border bg-danger-subtle px-3 py-1.75 text-caption text-danger-foreground"
            >
              {error}
            </p>
          ) : null}
          <SlotNotes schedule={schedule} />
        </div>
      ) : null}
    </li>
  );
}
