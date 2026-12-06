"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatDepartureTime, type Locale } from "@/lib/format-date";
import type { SyncReport } from "../types";
import { formatServiceDate } from "../utils/schedule-notes";
import { syncSummary } from "../utils/timetable";
import { CloseIcon } from "./icons";

export type SyncAction = "created" | "saved" | "enabled" | "disabled" | "deleted";

/** The last slot write's report, shown on its route group until dismissed. */
export interface SyncState {
  routeId: string;
  action: SyncAction;
  report: SyncReport;
}

function tripsHref(date: string, routeId: string): string {
  return `/admin/trips?${new URLSearchParams({ date, routeId }).toString()}`;
}

/**
 * T4: what a slot write did to its trips. "สร้าง N · นำออก N", then the kept
 * trips (each linking to that day in the trip list), the days that could not
 * be created, and the staff left unassigned. Dismissible.
 */
export function SyncPanel({ sync, onDismiss }: { sync: SyncState; onDismiss: () => void }) {
  const t = useTranslations("trips.schedules.sync");
  const tS = useTranslations("trips.schedules");
  const locale = useLocale() as Locale;
  const { report, routeId } = sync;
  const s = syncSummary(report);
  const reasons = (list: string[]) => list.map((r) => tS(`outdatedReason.${r}`)).join(", ");
  const head = [
    t(sync.action),
    t("counts", { created: s.created, removed: s.removed }),
    ...(s.repriced > 0 ? [t("repriced", { count: s.repriced })] : []),
  ].join(" · ");

  return (
    <div
      role="status"
      data-testid={`sync-panel-${routeId}`}
      className="overflow-hidden rounded-xl border border-success-border bg-success-subtle max-md:mx-0 md:mx-4 md:my-3"
    >
      <div className="flex items-center gap-2.5 py-1.5 pr-1.5 pl-3.5 text-lead text-success-foreground">
        <b className="flex-1 font-semibold">{head}</b>
        <button
          type="button"
          onClick={onDismiss}
          aria-label={t("dismiss")}
          data-testid="sync-dismiss"
          className="inline-flex size-10 flex-none items-center justify-center rounded-lg hover:bg-success-border/30 focus-visible:outline-2 focus-visible:outline-brand max-md:size-11"
        >
          <CloseIcon />
        </button>
      </div>
      {s.attention ? (
        <div className="flex flex-col gap-4 border-t border-success-border bg-surface px-3.5 py-3 text-sm md:flex-row md:gap-7">
          {report.kept.length > 0 ? (
            <section className="flex flex-1 flex-col gap-1.5">
              <h3 className="text-caption font-normal text-muted">
                {t("kept", { count: report.kept.length })}
              </h3>
              <ul className="flex flex-col gap-1.5">
                {report.kept.map((k) => (
                  <li
                    key={k.tripId}
                    className="flex flex-wrap items-baseline justify-between gap-x-2.5 leading-normal"
                  >
                    <span>
                      {t("keptItem", {
                        when: formatDepartureTime(k.departureAt, locale),
                        sold: k.seatsSold,
                        reasons: reasons(k.reasons),
                      })}
                    </span>
                    <Link
                      href={tripsHref(k.date, routeId)}
                      className="flex items-center font-semibold whitespace-nowrap max-lg:min-h-touch"
                    >
                      {t("viewTrips")}
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
          {report.skipped.length > 0 ? (
            <section className="flex flex-1 flex-col gap-1.5">
              <h3 className="text-caption font-normal text-muted">
                {t("skipped", { count: report.skipped.length })}
              </h3>
              <ul className="flex flex-col gap-1.5 leading-normal">
                {report.skipped.map((g) => (
                  <li key={`${g.date}-${g.reason}`}>
                    {formatServiceDate(g.date, locale)} · {tS(`gapReason.${g.reason}`)}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
          {report.unassigned.length > 0 ? (
            <section className="flex flex-1 flex-col gap-1.5">
              <h3 className="text-caption font-normal text-muted">
                {t("unassigned", { count: report.unassigned.length })}
              </h3>
              <ul className="flex flex-col gap-1.5 leading-normal">
                {report.unassigned.map((u) => (
                  <li key={`${u.tripId}-${u.staffName}`}>
                    {formatServiceDate(u.date, locale)} · {u.staffName}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
