"use client";

import { useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { useBusUsage } from "../api/use-buses";
import { useSchedules } from "../api/use-schedules";
import type { Schedule } from "../types";
import {
  busesWithActiveSlots,
  filterUsage,
  sortUsage,
  summarizeUsage,
  type UsageTypeFilter,
} from "../utils/bus-usage";
import { BusUsageCard } from "./bus-usage-card";
import { SearchIcon } from "./icons";
import { SlotDialog } from "./slot-dialog";
import { SyncPanel, type SyncState } from "./sync-panel";
import { SwitchTrack } from "./toggle-switch";

const TYPES: readonly UsageTypeFilter[] = ["all", "standard", "vip"];

function Chip({ tone, children }: { tone: "brand" | "idle" | "zero"; children: string }) {
  return (
    <span
      className={cn(
        "rounded-full px-2.5 py-0.75 text-caption font-semibold whitespace-nowrap",
        tone === "brand" && "bg-brand-subtle text-brand-subtle-foreground",
        tone === "idle" && "bg-warn-subtle text-warn-foreground",
        tone === "zero" && "bg-surface-sunken text-faint",
      )}
    >
      {children}
    </span>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="bus-usage-loading">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-48 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/**
 * /admin/schedules?view=buses (T10, T11): every bus with its weekly timeline
 * and slots, summary chips and filters (client-side: tens of buses). A slot
 * opens the same dialog as the route view; its report shows above the list.
 */
export function BusUsageView() {
  const t = useTranslations("trips.schedules");
  const tBuses = useTranslations("trips.schedules.buses");
  const tPicker = useTranslations("trips.schedules.picker");
  const tBus = useTranslations("trips.bus.type");
  const usage = useBusUsage();
  const schedules = useSchedules();
  const searchId = useId();
  const [type, setType] = useState<UsageTypeFilter>("all");
  const [idleOnly, setIdleOnly] = useState(false);
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<Schedule | null>(null);
  const [sync, setSync] = useState<SyncState | null>(null);

  const loaded = usage.data !== undefined && schedules.data !== undefined;
  const all = usage.data ?? [];
  const summary = summarizeUsage(all);
  const shown = sortUsage(filterUsage(all, { type, idleOnly, query }));
  const byId = new Map((schedules.data ?? []).map((s) => [s.id, s]));
  const busesWithSlots = busesWithActiveSlots(schedules.data ?? []);

  return (
    <div
      aria-busy={!loaded && !usage.isError && !schedules.isError}
      className="flex flex-col gap-4"
      data-testid="bus-usage-view"
    >
      {usage.isError || schedules.isError ? (
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("loadError")}</span>
            <Button
              intent="outline"
              size="sm"
              onClick={() => {
                void usage.refetch();
                void schedules.refetch();
              }}
            >
              {t("retry")}
            </Button>
          </div>
        </Alert>
      ) : !loaded ? (
        <Skeleton />
      ) : (
        <>
          {sync ? (
            <SyncPanel
              sync={sync}
              onDismiss={() => {
                setSync(null);
              }}
            />
          ) : null}
          <ul
            aria-label={tBuses("summary.label")}
            className="flex flex-wrap gap-2"
            data-testid="bus-summary"
          >
            <li>
              <Chip tone="brand">{tBuses("summary.total", { count: summary.total })}</Chip>
            </li>
            <li>
              <Chip tone="brand">{tBuses("summary.used", { count: summary.used })}</Chip>
            </li>
            <li>
              <Chip tone="idle">{tBuses("summary.idle", { count: summary.idle })}</Chip>
            </li>
            <li>
              <Chip tone="zero">{tBuses("summary.inactive", { count: summary.inactive })}</Chip>
            </li>
          </ul>
          <div
            role="group"
            aria-label={tBuses("filters.label")}
            className="flex flex-wrap items-center gap-x-3 gap-y-2.5 max-md:flex-col max-md:items-stretch"
          >
            <div
              role="group"
              aria-label={tPicker("type")}
              className="flex flex-none gap-0.5 rounded-[9px] bg-line p-0.75"
            >
              {TYPES.map((ty) => (
                <button
                  key={ty}
                  type="button"
                  aria-pressed={type === ty}
                  data-testid={`bus-usage-type-${ty}`}
                  onClick={() => {
                    setType(ty);
                  }}
                  className={cn(
                    "flex min-h-8 items-center justify-center rounded-md px-3 text-caption font-semibold whitespace-nowrap focus-visible:outline-2 focus-visible:outline-brand max-md:min-h-touch max-md:flex-1",
                    type === ty ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
                  )}
                >
                  {ty === "all" ? tPicker("all") : tBus(ty)}
                </button>
              ))}
            </div>
            <button
              type="button"
              role="switch"
              aria-checked={idleOnly}
              data-testid="bus-usage-idle-only"
              onClick={() => {
                setIdleOnly((v) => !v);
              }}
              className="flex min-h-touch items-center gap-2.5 rounded-field text-sm font-medium focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand md:min-h-10"
            >
              <SwitchTrack on={idleOnly} />
              {tBuses("filters.idleOnly")}
            </button>
            <label htmlFor={searchId} className="sr-only">
              {tPicker("search")}
            </label>
            <div className="flex h-10 w-55 items-center gap-2 rounded-field border border-divider bg-surface px-3 focus-within:border-brand max-md:h-11 max-md:w-full md:ml-auto">
              <SearchIcon className="size-4 text-disabled" />
              <input
                id={searchId}
                type="search"
                value={query}
                autoComplete="off"
                placeholder={tPicker("search")}
                data-testid="bus-usage-search"
                onChange={(e) => {
                  setQuery(e.target.value);
                }}
                className="min-w-0 flex-1 bg-transparent text-sm outline-none placeholder:text-disabled"
              />
            </div>
          </div>
          {all.length === 0 ? (
            <div
              data-testid="bus-usage-empty"
              className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
            >
              {tBuses("noBuses")}
            </div>
          ) : (
            <>
              <p className="text-sm text-muted" aria-live="polite" data-testid="bus-usage-shown">
                {tBuses("shown", { shown: shown.length, total: all.length })}
              </p>
              {shown.length === 0 ? (
                <div
                  data-testid="bus-usage-no-match"
                  className="flex min-h-32 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
                >
                  {tBuses("noMatch")}
                </div>
              ) : (
                <div className="flex flex-col gap-3">
                  {shown.map((u) => (
                    <BusUsageCard key={u.bus.id} usage={u} schedules={byId} onEdit={setEditing} />
                  ))}
                </div>
              )}
              <p className="text-caption text-muted">{tBuses("hint")}</p>
            </>
          )}
        </>
      )}
      {editing ? (
        <SlotDialog
          route={editing.route}
          schedule={editing}
          busesWithSlots={busesWithSlots}
          onClose={() => {
            setEditing(null);
          }}
          onSaved={(action, report, saved) => {
            setSync({ routeId: saved.route.id, action, report });
            setEditing(null);
          }}
        />
      ) : null}
    </div>
  );
}
