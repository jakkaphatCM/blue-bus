"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { ShowAllToggle } from "@/components/show-all-toggle";
import { blockReasonKey } from "@/lib/catalogue-block";
import { formatDateTime, type Locale } from "@/lib/format-date";
import { visibleRows } from "@/lib/visible-rows";
import { useDeleteRoute, useSetRouteActive } from "../api/use-routes";
import type { RouteDetail } from "../types";
import { schedulesHref } from "../utils/route-form";
import { blockCount, scheduleLine } from "../utils/route-status";
import { ConfirmRouteDialog, type RouteAction } from "./confirm-route-dialog";

export type RouteDialog = RouteAction;

const FULL = "w-full max-md:h-field max-md:text-base";
const ROW =
  "flex items-center justify-between gap-2.5 border-b border-warn-border/50 py-2 last:border-b-0";
const LINK = "inline-flex min-h-touch items-center self-start font-semibold text-brand";
/** Upcoming trips shown before "แสดงทั้งหมด"; the slots are few and always listed. */
const COLLAPSED_TRIPS = 5;

/**
 * What blocks the deactivation: every active slot (with a link to the
 * timetable) and the upcoming trips (each linking to its page), the first 5
 * then "แสดงทั้งหมด (n)" expanding the rest in place.
 */
function DeactivateBlockers({ route }: { route: RouteDetail }) {
  const t = useTranslations("routes.statusCard");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const { activeSchedules, upcomingTrips, reason } = route.deactivate;
  const [expanded, setExpanded] = useState(false);
  const tripsId = useId();
  const trips = visibleRows(upcomingTrips, COLLAPSED_TRIPS, expanded);

  if (activeSchedules.length === 0 && upcomingTrips.length === 0) {
    return (
      <Alert tone="warn" role="note" data-testid="route-deactivate-blocked">
        {t("cannotDeactivateReason", {
          reason: tRoot(blockReasonKey(reason), { count: blockCount(route, reason) }),
        })}
      </Alert>
    );
  }
  return (
    <Alert
      tone="warn"
      role="note"
      data-testid="route-deactivate-blocked"
      className="[&>div:last-child]:min-w-0 [&>div:last-child]:flex-1"
    >
      <div className="flex flex-col gap-1.5">
        <span>{t("cannotDeactivate")}</span>
        {activeSchedules.length > 0 ? (
          <div className="flex flex-col" data-testid="route-blocking-schedules">
            <h3 className="mt-1 text-caption font-semibold text-muted">
              {t("schedulesTitle", { count: activeSchedules.length })}
            </h3>
            <ul className="flex flex-col">
              {activeSchedules.map((slot) => (
                <li key={slot.id} className={ROW}>
                  <span className="tabular-nums">{scheduleLine(slot, tRoot)}</span>
                </li>
              ))}
            </ul>
            <Link href={schedulesHref(route.origin.province)} className={LINK}>
              {t("schedulesLink")} ›
            </Link>
          </div>
        ) : null}
        {upcomingTrips.length > 0 ? (
          <div className="flex flex-col" data-testid="route-blocking-trips">
            <h3 className="mt-1 text-caption font-semibold text-muted">
              {t("tripsTitle", { count: upcomingTrips.length })}
            </h3>
            <ul id={tripsId} className="flex flex-col">
              {trips.rows.map((trip) => (
                <li key={trip.id} className="border-b border-warn-border/50 last:border-b-0">
                  <Link
                    href={`/admin/trips/${trip.id}`}
                    className="flex min-h-touch items-center justify-between gap-2.5 py-1.5 text-ink no-underline hover:underline"
                  >
                    <span className="tabular-nums">{formatDateTime(trip.departureAt, locale)}</span>
                    {trip.booked > 0 ? (
                      <span className="rounded-full bg-warn-border/30 px-2 py-0.5 text-caption font-semibold whitespace-nowrap text-warn-foreground">
                        {t("booked", { count: trip.booked })}
                      </span>
                    ) : (
                      <span className="text-caption text-muted">{t("noBookings")}</span>
                    )}
                  </Link>
                </li>
              ))}
            </ul>
            {trips.hidden > 0 || expanded ? (
              <ShowAllToggle
                expanded={expanded}
                total={upcomingTrips.length}
                controls={tripsId}
                onToggle={() => {
                  setExpanded((e) => !e);
                }}
              />
            ) : null}
          </div>
        ) : null}
      </div>
    </Alert>
  );
}

/**
 * The card's content: deactivate (or activate), then delete. A blocked action
 * says why and its button is disabled. `onOpen` asks for the confirm dialog of
 * an allowed action.
 */
export function RouteStatusPanel({
  route,
  onOpen,
}: {
  route: RouteDetail;
  onOpen: (dialog: RouteDialog) => void;
}) {
  const t = useTranslations("routes.statusCard");
  const tRoot = useTranslations();
  const { deactivate, delete: del } = route;

  return (
    <>
      {route.status === "active" ? (
        <>
          {deactivate.allowed ? (
            <p className="text-sm leading-normal text-muted">{t("deactivateHint")}</p>
          ) : (
            <>
              <DeactivateBlockers route={route} />
              <p className="text-caption leading-normal text-muted max-md:hidden">
                {t("blockedHint")}
              </p>
            </>
          )}
          <Button
            intent="danger-outline"
            data-testid="route-deactivate"
            disabled={!deactivate.allowed}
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
          <p className="text-sm leading-normal text-muted">{t("activateHint")}</p>
          <Button
            data-testid="route-activate"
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
        {del.allowed ? null : (
          <p data-testid="route-delete-blocked">
            {t("cannotDelete", {
              reason: tRoot(blockReasonKey(del.reason), { count: blockCount(route, del.reason) }),
            })}
          </p>
        )}
      </div>
      <Button
        intent="danger-outline"
        data-testid="route-delete"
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
export function RouteStatusCard({
  route,
  onDeleted,
}: {
  route: RouteDetail;
  /** The route is gone: leave its page. */
  onDeleted: () => void;
}) {
  const t = useTranslations("routes.statusCard");
  const setActive = useSetRouteActive(route.id);
  const remove = useDeleteRoute(route.id);
  // The captured action: the cache gets the new status before the dialog
  // closes, and the open dialog must not flip to the opposite action.
  const [dialog, setDialog] = useState<RouteDialog | null>(null);

  const run = async (action: RouteDialog): Promise<void> => {
    if (action === "delete") {
      await remove.mutateAsync();
      onDeleted();
      return;
    }
    await setActive.mutateAsync(action === "activate");
  };

  return (
    <section
      data-testid="route-status-card"
      aria-labelledby="route-status-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <h2 id="route-status-title" className="text-base font-semibold">
        {t("title")}
      </h2>
      <RouteStatusPanel route={route} onOpen={setDialog} />
      {dialog ? (
        <ConfirmRouteDialog
          action={dialog}
          route={route}
          onConfirm={() => run(dialog)}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
    </section>
  );
}
