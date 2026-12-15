"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { RouteLabel } from "@/components/route-arrow";
import { ShowAllToggle } from "@/components/show-all-toggle";
import { formatDateTime, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { visibleRows } from "@/lib/visible-rows";
import { useDeleteBus, useSetBusActive } from "../api/use-buses";
import type { BusDetail, BusUpcomingTrip } from "../types";
import { busBlockCount, deleteBlockKey, splitUpcomingTrips } from "../utils/bus-status";
import { weekdaysLabel } from "../utils/weekdays";
import { ConfirmBusDialog, type BusAction } from "./confirm-bus-dialog";

const FULL = "w-full max-md:h-field max-md:text-base";
const ROW =
  "flex flex-wrap items-center justify-between gap-x-2.5 gap-y-1 border-b border-warn-border/50 py-2 last:border-b-0";
const LINK = "inline-flex min-h-touch items-center self-start font-semibold text-brand";
const TITLE = "mt-1 text-caption font-semibold text-muted";
const TRIP_LINK = "inline-flex min-h-touch items-center font-semibold whitespace-nowrap text-brand";
/** Trips shown per group before "แสดงทั้งหมด". */
const COLLAPSED_TRIPS = 2;
/** The timetable's per-bus view. */
const SCHEDULES_HREF = "/admin/schedules?view=buses";

function TripLine({ trip, locale }: { trip: BusUpcomingTrip; locale: Locale }) {
  return (
    <span className="min-w-0 tabular-nums">
      {formatDateTime(trip.departureAt, locale)} ·{" "}
      <RouteLabel origin={trip.origin} destination={trip.destination} locale={locale} />
    </span>
  );
}

/**
 * What still uses the bus, as a warning (the deactivation is never refused):
 * the active slots, the booked trips (they keep running with this bus; each
 * links to its trip page, where it can be cancelled) and the movable ones
 * (each with a link to its edit page). An inactive bus keeps the list, so the
 * Admin can still move or cancel its trips after deactivating it. Each trip
 * group shows its first rows, then "+ อีก n เที่ยว"; "แสดงทั้งหมด" expands
 * both. On a narrow screen the rows stay hidden until expanded.
 */
function UsageWarning({ bus }: { bus: BusDetail }) {
  const t = useTranslations("buses.statusCard");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const [expanded, setExpanded] = useState(false);
  const listId = useId();
  const { activeSchedules } = bus;
  const groups = splitUpcomingTrips(bus.upcomingTrips);
  const booked = visibleRows(groups.booked, COLLAPSED_TRIPS, expanded);
  const movable = visibleRows(groups.movable, COLLAPSED_TRIPS, expanded);
  const collapsedRows = booked.hidden + movable.hidden > 0;
  // Narrow screens hide every row until expanded.
  const rowClass = expanded ? undefined : "max-md:hidden";
  const inactive = bus.status === "inactive";
  // An inactive bus names what is left below it: trips, or only the timetable.
  const introKey = !inactive
    ? "inUse"
    : bus.upcomingTrips.length > 0
      ? "inUseInactive"
      : "inUseInactiveSchedules";
  // Every row the toggle reveals: a narrow screen hides the slots too.
  const totalRows = activeSchedules.length + bus.upcomingTrips.length;

  return (
    <Alert
      tone="warn"
      role="note"
      data-testid="bus-in-use"
      className="[&>div:last-child]:min-w-0 [&>div:last-child]:flex-1"
    >
      <div id={listId} className="flex flex-col gap-1.5">
        <span>{t(introKey)}</span>
        {activeSchedules.length > 0 ? (
          <div className="flex flex-col" data-testid="bus-active-schedules">
            <h3 className={TITLE}>
              {t(inactive ? "schedulesTitleInactive" : "schedulesTitle", {
                count: activeSchedules.length,
              })}
            </h3>
            <ul className={cn("flex flex-col", rowClass)}>
              {activeSchedules.map((slot) => (
                <li key={slot.id} className={ROW}>
                  <span className="min-w-0 tabular-nums">
                    {slot.departureTime} · {weekdaysLabel(slot.weekdays, tRoot)} ·{" "}
                    <RouteLabel
                      origin={slot.origin}
                      destination={slot.destination}
                      locale={locale}
                    />
                  </span>
                </li>
              ))}
            </ul>
            <Link href={SCHEDULES_HREF} className={LINK}>
              {t("schedulesLink")} ›
            </Link>
          </div>
        ) : null}
        {groups.booked.length > 0 ? (
          <div className="flex flex-col" data-testid="bus-booked-trips">
            <h3 className={TITLE}>{t("bookedTitle", { count: groups.booked.length })}</h3>
            <ul className={cn("flex flex-col", rowClass)}>
              {booked.rows.map((trip) => (
                <li key={trip.id} data-testid="bus-booked-trip" className={ROW}>
                  <TripLine trip={trip} locale={locale} />
                  <span className="flex items-center gap-x-2.5">
                    {/* Not movable can also mean only a hold or an unpaid order: no "มีผู้จอง 0". */}
                    {trip.booked > 0 ? (
                      <span className="rounded-full bg-warn-border/30 px-2 py-0.5 text-caption font-semibold whitespace-nowrap text-warn-foreground">
                        {t("booked", { count: trip.booked })}
                      </span>
                    ) : null}
                    <Link href={`/admin/trips/${trip.id}`} className={TRIP_LINK}>
                      {t("viewTrip")} ›
                    </Link>
                  </span>
                </li>
              ))}
              {booked.hidden > 0 ? (
                <li className={cn(ROW, "text-caption text-muted")}>
                  {t("moreTrips", { count: booked.hidden })}
                </li>
              ) : null}
            </ul>
            <p className={cn("mt-1 text-caption", rowClass)}>{t("bookedNote")}</p>
          </div>
        ) : null}
        {groups.movable.length > 0 ? (
          <div className="flex flex-col" data-testid="bus-movable-trips">
            <h3 className={TITLE}>{t("movableTitle", { count: groups.movable.length })}</h3>
            <ul className={cn("flex flex-col", rowClass)}>
              {movable.rows.map((trip) => (
                <li key={trip.id} data-testid="bus-movable-trip" className={ROW}>
                  <TripLine trip={trip} locale={locale} />
                  <Link href={`/admin/trips/${trip.id}`} className={TRIP_LINK}>
                    {t("editTrip")} ›
                  </Link>
                </li>
              ))}
              {movable.hidden > 0 ? (
                <li className={cn(ROW, "text-caption text-muted")}>
                  {t("moreTrips", { count: movable.hidden })}
                </li>
              ) : null}
            </ul>
          </div>
        ) : null}
        {collapsedRows || expanded ? (
          <ShowAllToggle
            expanded={expanded}
            total={totalRows}
            controls={listId}
            onToggle={() => {
              setExpanded((e) => !e);
            }}
          />
        ) : (
          // Nothing collapsed on a wide screen, but a narrow one hides the rows.
          <ShowAllToggle
            expanded={false}
            total={totalRows}
            controls={listId}
            className="md:hidden"
            onToggle={() => {
              setExpanded(true);
            }}
          />
        )}
      </div>
    </Alert>
  );
}

/**
 * The card's content: deactivate (never refused; what still uses the bus is a
 * warning) or activate, then delete. `onOpen` asks for the confirm dialog.
 */
export function BusStatusPanel({
  bus,
  onOpen,
}: {
  bus: BusDetail;
  onOpen: (dialog: BusAction) => void;
}) {
  const t = useTranslations("buses.statusCard");
  const tRoot = useTranslations();
  const del = bus.delete;
  const deleteKey = deleteBlockKey(del);
  const inUse = bus.activeSchedules.length > 0 || bus.upcomingTrips.length > 0;

  return (
    <>
      {bus.status === "active" ? (
        <>
          {inUse ? (
            <UsageWarning bus={bus} />
          ) : (
            <p className="text-sm leading-normal text-muted" data-testid="bus-unused">
              {t("unused")}
            </p>
          )}
          <Button
            intent="danger-outline"
            data-testid="bus-deactivate"
            onClick={() => {
              onOpen("deactivate");
            }}
            className={FULL}
          >
            {t("deactivate")}
          </Button>
        </>
      ) : (
        <>
          <p className="text-sm leading-normal text-muted">{t("inactiveHint")}</p>
          {inUse ? <UsageWarning bus={bus} /> : null}
          <Button
            data-testid="bus-activate"
            onClick={() => {
              onOpen("activate");
            }}
            className={FULL}
          >
            {t("activate")}
          </Button>
        </>
      )}
      <hr className="border-line max-md:hidden" />
      <div className="flex flex-col gap-1.5 text-sm leading-normal text-muted">
        <p className="max-md:hidden">{t("deleteRule")}</p>
        {deleteKey ? (
          <p data-testid="bus-delete-blocked">
            {t("cannotDelete", {
              reason: tRoot(deleteKey, { count: busBlockCount(bus, del.reason) }),
            })}
          </p>
        ) : null}
      </div>
      <Button
        intent="danger-outline"
        data-testid="bus-delete"
        disabled={!del.allowed}
        onClick={() => {
          onOpen("delete");
        }}
        className={FULL}
      >
        {t("delete")}
      </Button>
    </>
  );
}

/** "สถานะ": deactivate / activate and delete, each behind a confirm. */
export function BusStatusCard({
  bus,
  onDeleted,
}: {
  bus: BusDetail;
  /** The bus is gone (its detail already settled by the hook): leave its page. */
  onDeleted: () => void;
}) {
  const t = useTranslations("buses.statusCard");
  const setActive = useSetBusActive(bus.id);
  const remove = useDeleteBus(bus.id);
  // The captured action: the cache gets the new status before the dialog
  // closes, and the open dialog must not flip to the opposite action.
  const [dialog, setDialog] = useState<BusAction | null>(null);

  const run = async (action: BusAction): Promise<void> => {
    if (action === "delete") {
      await remove.mutateAsync();
      onDeleted();
      return;
    }
    await setActive.mutateAsync(action === "activate");
  };

  return (
    <section
      data-testid="bus-status-card"
      aria-labelledby="bus-status-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <h2 id="bus-status-title" className="text-base font-semibold">
        {t("title")}
      </h2>
      <BusStatusPanel bus={bus} onOpen={setDialog} />
      {dialog ? (
        <ConfirmBusDialog
          action={dialog}
          bus={bus}
          onConfirm={() => run(dialog)}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
    </section>
  );
}
