"use client";

import { useLocale, useTranslations } from "next-intl";
import type { Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { BusSlot, BusUsage, Schedule } from "../types";
import { arrivalOf, weekdaysLabel } from "../utils/timetable";
import { isIdle } from "../utils/bus-usage";
import { BusName } from "./bus-name";
import { BusTimeline } from "./bus-timeline";
import { WarnIcon } from "./icons";

function SlotLine({
  slot,
  schedule,
  onEdit,
}: {
  slot: BusSlot;
  /** The full slot, for the dialog and its ⚠ count; absent until the slots load. */
  schedule: Schedule | undefined;
  onEdit: (schedule: Schedule) => void;
}) {
  const t = useTranslations("trips.schedules");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const arrival = arrivalOf(slot.departureTime, slot.durationMinutes);
  const gaps = slot.active ? (schedule?.gaps.length ?? 0) : 0;
  const body = (
    <>
      <span
        aria-hidden="true"
        className={cn(
          "mt-1.5 size-2.5 flex-none rounded-[3px] md:mt-0",
          slot.active ? "bg-brand" : "border border-divider",
        )}
        style={
          slot.active
            ? undefined
            : {
                backgroundImage:
                  "repeating-linear-gradient(45deg, var(--color-divider) 0 3px, var(--color-surface-muted) 3px 6px)",
              }
        }
      />
      <span className={cn("min-w-0 flex-1 leading-snug", !slot.active && "text-disabled")}>
        <span className="font-medium tabular-nums">
          {slot.departureTime}–{arrival.time}
        </span>{" "}
        {arrival.nextDay ? (
          <span className="text-xs font-semibold text-muted">{t("slot.nextDay")} </span>
        ) : null}
        {weekdaysLabel(slot.weekdays, tRoot)} ·{" "}
        {routeLabel(slot.route.origin, slot.route.destination, locale)}
        {slot.active ? null : (
          <span className="ml-2 rounded-full border border-divider bg-surface-sunken px-2 py-px text-xs font-semibold whitespace-nowrap text-faint">
            {t("slot.off")}
          </span>
        )}
        {gaps > 0 ? (
          <span className="ml-2 inline-flex items-center gap-1 text-xs font-semibold text-warn-foreground">
            <WarnIcon className="size-3.5" />
            {t("buses.gapCount", { count: gaps })}
          </span>
        ) : null}
      </span>
    </>
  );
  const action = "flex-none text-caption font-semibold whitespace-nowrap text-brand";
  return (
    <li
      className="border-b border-surface-sunken last:border-b-0"
      data-testid={`bus-slot-${slot.id}`}
    >
      {schedule ? (
        <button
          type="button"
          aria-label={t("slot.edit", { time: slot.departureTime })}
          data-testid={`bus-slot-edit-${slot.id}`}
          onClick={() => {
            onEdit(schedule);
          }}
          className="flex min-h-touch w-full items-start gap-2 rounded-field px-1.5 py-2 text-left text-sm hover:bg-page focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand md:min-h-10 md:items-center md:py-1"
        >
          {body}
          <span aria-hidden="true" className={cn(action, "md:self-center")}>
            {t("buses.edit")} ›
          </span>
        </button>
      ) : (
        <div className="flex min-h-touch w-full items-start gap-2 px-1.5 py-2 text-sm md:min-h-10 md:items-center md:py-1">
          {body}
        </div>
      )}
    </li>
  );
}

/**
 * One bus (T10 card, T11 card): full plate, type and seats, N trips/week,
 * its weekly timeline and its slots. An idle bus and an inactive bus show a
 * dashed box instead; an inactive one is greyed.
 */
export function BusUsageCard({
  usage,
  schedules,
  onEdit,
}: {
  usage: BusUsage;
  schedules: ReadonlyMap<string, Schedule>;
  onEdit: (schedule: Schedule) => void;
}) {
  const t = useTranslations("trips.schedules");
  const tSlot = useTranslations("trips.schedules.slot");
  const { bus, slots } = usage;
  const inactive = bus.status === "inactive";
  const idle = isIdle(usage);
  const chip =
    "self-start rounded-full px-2.5 py-0.75 text-caption font-semibold whitespace-nowrap";
  const sorted = [...slots].sort((a, b) => a.departureTime.localeCompare(b.departureTime));
  return (
    <article
      data-testid={`bus-card-${bus.id}`}
      data-inactive={inactive}
      aria-label={bus.plate}
      className={cn(
        "grid gap-3 rounded-card border border-line p-3.5 md:grid-cols-[200px_minmax(0,1fr)] md:gap-5 md:p-4",
        inactive ? "bg-surface-muted" : "bg-surface",
      )}
    >
      <div className="flex min-w-0 flex-col gap-1.5 max-md:flex-row max-md:flex-wrap max-md:items-center max-md:justify-between">
        <div className="flex flex-col gap-1.5">
          <BusName
            bus={bus}
            plateOnly
            className={cn("text-lg leading-snug [&>b]:text-lg", inactive && "text-faint")}
          />
          <span className="text-sm text-muted">
            <BusTypeSeats bus={bus} />
          </span>
        </div>
        {inactive ? (
          <span className={cn(chip, "bg-surface-sunken text-faint")}>
            {t("buses.inactiveBadge")}
          </span>
        ) : idle ? (
          <span
            className={cn(chip, "border border-warn-border bg-warn-subtle text-warn-foreground")}
          >
            {t("buses.idleBadge")}
          </span>
        ) : (
          <span className={cn(chip, "bg-brand-subtle text-brand-subtle-foreground")}>
            {tSlot("perWeek", { count: usage.tripsPerWeek })}
          </span>
        )}
      </div>
      <div className="flex min-w-0 flex-col gap-2.5">
        {slots.length === 0 ? (
          <p className="rounded-xl border border-dashed border-divider p-3.5 text-sm leading-normal text-ink-soft">
            {inactive ? t("buses.inactiveBox") : t("buses.idleBox")}
          </p>
        ) : (
          <>
            <BusTimeline slots={slots} plate={bus.plate} />
            <ul
              aria-label={t("buses.slots", { plate: bus.plate })}
              className="border-t border-surface-sunken"
            >
              {sorted.map((slot) => (
                <SlotLine
                  key={slot.id}
                  slot={slot}
                  schedule={schedules.get(slot.id)}
                  onEdit={onEdit}
                />
              ))}
            </ul>
          </>
        )}
      </div>
    </article>
  );
}

function BusTypeSeats({ bus }: { bus: BusUsage["bus"] }) {
  const t = useTranslations("trips.bus");
  return (
    <>
      {t(`type.${bus.type}`)} · {t("seats", { count: bus.capacity })}
    </>
  );
}
