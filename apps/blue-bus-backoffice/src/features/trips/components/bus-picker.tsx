"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Button } from "@/components/button";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { isProbeComplete } from "../api/trips-api";
import { useBuses } from "../api/use-buses";
import type { AdminBus, BusType, SlotProbe, TripProbe } from "../types";
import {
  busConflictCount,
  closesPicker,
  pickerBuses,
  searchKeyAction,
  type BusTypeFilter,
} from "../utils/bus-picker";
import { weekdaysLabel } from "../utils/timetable";
import { BusName } from "./bus-name";
import { CheckIcon, ChevronIcon, SearchIcon } from "./icons";

const TYPES: readonly BusTypeFilter[] = ["all", "standard", "vip"];

export interface BusPickerProps {
  /** Id of the trigger button, for the field's `<label htmlFor>`. */
  id: string;
  /** Id of the field's label: the trigger is named "label + chosen bus". */
  labelId?: string;
  /** Availability to check: slot mode (timetable) or trip mode (one-off trip). */
  probe?: SlotProbe | TripProbe;
  /** The chosen bus, or null. */
  value: { id: string; plate: string; type: BusType; capacity: number } | null;
  onChange: (bus: AdminBus) => void;
  /** The slot's saved bus: listed first and marked "รถปัจจุบันของรอบนี้". */
  currentBusId?: string;
  /** Buses that have any slot; a free bus outside it reads "ยังไม่มีรอบ". */
  busesWithSlots?: ReadonlySet<string>;
  /** What "ว่าง" is checked for, e.g. "21:00–06:30 ทุกวัน". */
  availabilityLabel?: string;
  invalid?: boolean;
  describedBy?: string;
}

/** The first clash, in words, plus "and N more". */
function useClashText() {
  const t = useTranslations("trips.schedules.picker");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  return (bus: AdminBus): string => {
    const slot = bus.slotConflicts?.[0];
    const trip = bus.tripConflicts?.[0];
    let text = "";
    if (slot) {
      text = t("clashSlot", {
        route: routeLabel(slot.route.origin, slot.route.destination, locale),
        time: `${slot.departureTime}–${slot.arrivalTime}`,
        weekdays: weekdaysLabel(slot.weekdays, tRoot),
      });
    } else if (trip) {
      text = t("clashTrip", {
        route: routeLabel(trip.route.origin, trip.route.destination, locale),
        time: `${formatTime(trip.departureAt)}–${formatTime(trip.arrivalAt)}`,
      });
    }
    const more = busConflictCount(bus) - 1;
    return more > 0 ? `${text} ${t("more", { count: more })}` : text;
  };
}

/**
 * T2/T3: the bus field. The trigger shows the chosen bus by full plate; it
 * opens a list with type tabs and a plate search, free buses first ("ว่าง"),
 * busy ones disabled with what they clash with. Without a complete probe it
 * lists the buses without availability. Only active buses are offered.
 */
export function BusPicker({
  id,
  labelId,
  probe,
  value,
  onChange,
  currentBusId,
  busesWithSlots,
  availabilityLabel,
  invalid = false,
  describedBy,
}: BusPickerProps) {
  const t = useTranslations("trips.schedules.picker");
  const tBus = useTranslations("trips.bus.type");
  const tPage = useTranslations("trips.schedules");
  const panelId = useId();
  const valueId = useId();
  const searchId = useId();
  const name = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [type, setType] = useState<BusTypeFilter>("all");
  const [query, setQuery] = useState("");
  const complete = probe !== undefined && isProbeComplete(probe);
  const buses = useBuses(complete ? probe : undefined);
  const clash = useClashText();
  const { free, busy } = pickerBuses(buses.data ?? [], { type, query, currentBusId });
  const selectedBusy =
    complete &&
    value !== null &&
    (buses.data ?? []).some((b) => b.id === value.id && busConflictCount(b) > 0);
  const tripMode = probe !== undefined && !("departureTime" in probe);

  const close = () => {
    setOpen(false);
    triggerRef.current?.focus();
  };

  const row = (bus: AdminBus, isBusy: boolean) => {
    const selected = value?.id === bus.id;
    const note = isBusy
      ? clash(bus)
      : bus.id === currentBusId
        ? t("current")
        : complete && busesWithSlots && !busesWithSlots.has(bus.id)
          ? t("idle")
          : null;
    return (
      <li key={bus.id}>
        <label
          data-testid={`bus-option-${bus.id}`}
          data-busy={isBusy}
          className={cn(
            "flex min-h-touch items-center gap-2.5 border-b border-surface-sunken px-3 py-1.25 text-sm has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-brand",
            isBusy
              ? "cursor-not-allowed bg-surface-muted text-disabled"
              : "cursor-pointer hover:bg-page",
            selected && "bg-brand-subtle/40 shadow-[inset_3px_0_0_var(--color-brand)]",
          )}
        >
          <input
            type="radio"
            name={name}
            value={bus.id}
            checked={selected}
            disabled={isBusy}
            // Arrow keys move the choice and keep the list open for browsing.
            onChange={() => {
              onChange(bus);
            }}
            // A pointer click (also when it lands on the row's label) picks
            // and closes; arrow keys fire clicks with detail 0 and keep it open.
            onClick={(e) => {
              if (closesPicker({ kind: "click", detail: e.detail })) close();
            }}
            onKeyDown={(e) => {
              if (!closesPicker({ kind: "key", key: e.key })) return;
              // Enter must not submit the dialog's form; Esc closes only the list.
              e.preventDefault();
              e.stopPropagation();
              close();
            }}
            className="sr-only"
          />
          <span className="flex min-w-0 flex-1 flex-col gap-px leading-snug">
            <BusName bus={bus} className={cn(isBusy && "[&_*]:text-disabled")} />
            {note ? <span className="text-xs text-warn-foreground">{note}</span> : null}
          </span>
          {selected ? (
            <span className="flex flex-none items-center gap-1 text-xs font-semibold whitespace-nowrap text-brand-subtle-foreground">
              <CheckIcon className="size-3.5" />
              {t("selected")}
            </span>
          ) : isBusy ? (
            <span className="flex-none rounded-full border border-divider bg-surface-sunken px-2 py-px text-xs font-semibold whitespace-nowrap text-faint">
              {t("busy")}
            </span>
          ) : complete ? (
            <span className="flex-none rounded-full border border-success-border bg-success-subtle px-2 py-px text-xs font-semibold whitespace-nowrap text-success-foreground">
              {t("free")}
            </span>
          ) : null}
        </label>
      </li>
    );
  };

  const section =
    "border-b border-surface-sunken bg-surface-muted px-3 py-1.25 text-xs font-semibold text-faint";

  return (
    <div className="flex flex-col gap-1.5">
      <button
        ref={triggerRef}
        id={id}
        type="button"
        aria-expanded={open}
        aria-controls={panelId}
        aria-labelledby={labelId ? `${labelId} ${valueId}` : undefined}
        aria-describedby={describedBy}
        data-testid="bus-picker-trigger"
        onClick={() => {
          setOpen((o) => !o);
        }}
        className={cn(
          "flex min-h-field items-center justify-between gap-2 rounded-field border border-line-strong bg-surface px-3 py-2 text-left text-[15px] focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
          open && "border-brand ring-1 ring-brand",
          invalid && "border-danger-strong ring-1 ring-danger-strong",
        )}
      >
        <span id={valueId}>
          {value ? <BusName bus={value} /> : <span className="text-disabled">{t("choose")}</span>}
        </span>
        <ChevronIcon className={cn("size-4 text-muted", open && "rotate-180")} />
      </button>
      {selectedBusy && !invalid ? (
        <p className="text-caption text-warn-foreground" data-testid="bus-selected-busy">
          {t("selectedBusy")}
        </p>
      ) : null}
      {open ? (
        <div
          id={panelId}
          data-testid="bus-picker"
          className="overflow-hidden rounded-field border border-line-strong bg-surface shadow-lg"
        >
          <div className="flex flex-wrap items-center gap-2 border-b border-line bg-surface-muted p-2">
            <div
              role="group"
              aria-label={t("type")}
              className="flex flex-none gap-0.5 rounded-[9px] bg-line p-0.75"
            >
              {TYPES.map((ty) => (
                <button
                  key={ty}
                  type="button"
                  aria-pressed={type === ty}
                  data-testid={`bus-type-${ty}`}
                  onClick={() => {
                    setType(ty);
                  }}
                  className={cn(
                    "flex min-h-8 items-center rounded-md px-3 text-caption font-semibold whitespace-nowrap focus-visible:outline-2 focus-visible:outline-brand max-lg:min-h-touch",
                    type === ty ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
                  )}
                >
                  {ty === "all" ? t("all") : tBus(ty)}
                </button>
              ))}
            </div>
            <label htmlFor={searchId} className="sr-only">
              {t("search")}
            </label>
            <div className="flex h-9 min-w-40 flex-1 items-center gap-2 rounded-lg border border-divider bg-surface px-2.5 focus-within:border-brand max-lg:h-11">
              <SearchIcon className="size-4 text-disabled" />
              <input
                id={searchId}
                type="search"
                value={query}
                autoComplete="off"
                placeholder={t("search")}
                data-testid="bus-search"
                onKeyDown={(e) => {
                  const action = searchKeyAction(e.key, e.nativeEvent.isComposing);
                  if (action === "none") return;
                  // Enter must not submit the dialog's form; Esc closes only
                  // the list, not the dialog.
                  e.preventDefault();
                  if (action === "close") {
                    e.stopPropagation();
                    close();
                  }
                }}
                onChange={(e) => {
                  setQuery(e.target.value);
                }}
                className="min-w-0 flex-1 bg-transparent text-caption outline-none placeholder:text-disabled"
              />
            </div>
          </div>
          <div aria-busy={buses.isFetching} className="max-h-80 overflow-y-auto">
            {buses.isPending ? (
              <div aria-hidden="true" className="flex flex-col gap-px p-2">
                {[0, 1, 2].map((i) => (
                  <div key={i} className="h-11 animate-pulse rounded-md bg-surface-sunken" />
                ))}
              </div>
            ) : buses.isError ? (
              <div className="flex flex-wrap items-center gap-3 px-3 py-3 text-sm text-danger">
                <span>{t("loadError")}</span>
                <Button intent="outline" size="sm" onClick={() => void buses.refetch()}>
                  {tPage("retry")}
                </Button>
              </div>
            ) : (
              <fieldset className="min-w-0">
                <legend className="sr-only">{t("choose")}</legend>
                {free.length + busy.length === 0 ? (
                  <p className="px-3 py-4 text-sm text-faint">{t("empty")}</p>
                ) : null}
                {free.length > 0 ? (
                  <>
                    <p className={section}>
                      {!complete
                        ? t("noProbe")
                        : availabilityLabel
                          ? t("freeFor", { when: availabilityLabel })
                          : t("free")}
                    </p>
                    <ul>{free.map((b) => row(b, false))}</ul>
                  </>
                ) : null}
                {busy.length > 0 ? (
                  <>
                    <p className={section}>{t("busy")}</p>
                    <ul>{busy.map((b) => row(b, true))}</ul>
                  </>
                ) : null}
              </fieldset>
            )}
          </div>
          <p className="border-t border-surface-sunken px-3 py-2 text-xs leading-normal text-faint">
            {!complete ? t("footNoProbe") : tripMode ? t("footTrip") : t("footSlot")}
          </p>
        </div>
      ) : null}
    </div>
  );
}
