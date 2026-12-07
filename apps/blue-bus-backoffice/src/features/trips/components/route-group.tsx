"use client";

import { useLocale, useTranslations } from "next-intl";
import { Button } from "@/components/button";
import type { Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import type { AdminRoute, Schedule, SyncReport } from "../types";
import { routeTitleUnderProvince } from "../utils/provinces";
import { slotCounts } from "../utils/schedule-notes";
import { PlusIcon } from "./icons";
import { SlotRow } from "./slot-row";
import { SyncPanel, type SyncState } from "./sync-panel";

export interface RouteGroupProps {
  route: AdminRoute;
  /** The route's slots, in departure order. */
  schedules: Schedule[];
  /** The last write's report when it was on this route. */
  sync: SyncState | null;
  onDismissSync: () => void;
  onAdd: () => void;
  onEdit: (schedule: Schedule) => void;
  onDisable: (schedule: Schedule) => void;
  onDelete: (schedule: Schedule) => void;
  onEnabled: (schedule: Schedule, report: SyncReport) => void;
}

/**
 * A route under its province heading (T1 group, T7 card). The title's origin
 * is the station name only, since the heading names the province. An unusable
 * route is greyed and cannot take a new slot; its slots can still be edited,
 * switched off or deleted.
 */
export function RouteGroup({
  route,
  schedules,
  sync,
  onDismissSync,
  onAdd,
  onEdit,
  onDisable,
  onDelete,
  onEnabled,
}: RouteGroupProps) {
  const t = useTranslations("trips.schedules.route");
  const locale = useLocale() as Locale;
  const title = routeTitleUnderProvince(route, locale);
  const counts = slotCounts(schedules);
  const inactive = !route.usable;
  const chip = "rounded-full px-2.5 py-0.75 text-caption font-semibold whitespace-nowrap";

  return (
    <section
      data-testid={`route-group-${route.id}`}
      aria-label={title}
      className={cn(
        "flex flex-col overflow-hidden rounded-card border border-line bg-surface max-md:gap-3 max-md:p-3.5",
        inactive && "max-md:bg-surface-muted",
      )}
    >
      <div
        className={cn(
          "max-md:contents md:flex md:items-center md:gap-3 md:border-b md:border-line md:px-4 md:py-3",
          inactive ? "md:bg-surface-sunken" : "md:bg-surface-muted",
        )}
      >
        <h3 className={cn("text-base leading-snug font-semibold", inactive && "text-faint")}>
          {title}
        </h3>
        <span className="flex flex-wrap gap-1.5 max-md:-mt-1">
          {inactive ? (
            <span
              className={cn(chip, "border border-divider bg-surface-sunken text-muted")}
              data-testid="route-inactive"
            >
              {t("inactive")}
            </span>
          ) : null}
          <span
            className={cn(
              chip,
              counts.total === 0
                ? "bg-surface-sunken text-faint"
                : "bg-brand-subtle text-brand-subtle-foreground",
            )}
          >
            {counts.total === 0 ? t("noSlots") : t("counts", counts)}
          </span>
        </span>
        <span className="flex-1 max-md:hidden" />
        <Button
          intent="outline"
          size="sm"
          disabled={inactive}
          onClick={onAdd}
          aria-label={t("addFor", { route: title })}
          data-testid={`route-add-${route.id}`}
          className="max-md:order-last max-md:h-11 max-md:w-full max-md:text-base"
        >
          <PlusIcon className="size-4" />
          {t("add")}
        </Button>
      </div>
      {sync ? <SyncPanel sync={sync} onDismiss={onDismissSync} /> : null}
      {schedules.length > 0 ? (
        <ul className="flex flex-col max-md:gap-3">
          {schedules.map((s) => (
            <SlotRow
              key={s.id}
              schedule={s}
              onEdit={() => {
                onEdit(s);
              }}
              onDisable={() => {
                onDisable(s);
              }}
              onDelete={() => {
                onDelete(s);
              }}
              onEnabled={(report) => {
                onEnabled(s, report);
              }}
            />
          ))}
        </ul>
      ) : inactive ? (
        <p className="text-sm text-faint md:p-4">{t("inactiveEmpty")}</p>
      ) : (
        <p className="rounded-field border border-dashed border-divider p-3.5 text-sm text-faint max-md:hidden md:mx-4 md:my-3">
          {t("empty")}
        </p>
      )}
    </section>
  );
}
