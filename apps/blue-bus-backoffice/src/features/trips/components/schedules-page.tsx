"use client";

import { useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useAdminRoutes, useSchedules } from "../api/use-schedules";
import type { AdminRoute, Schedule, SyncReport } from "../types";
import { busesWithActiveSlots } from "../utils/bus-usage";
import { groupByOriginProvince } from "../utils/provinces";
import { BusUsageView } from "./bus-usage-view";
import { ConfirmSlotDialog } from "./confirm-slot-dialog";
import { ProvincePanel } from "./province-panel";
import { ProvinceSelect } from "./province-select";
import { RouteGroup } from "./route-group";
import { SlotDialog } from "./slot-dialog";
import type { SyncAction, SyncState } from "./sync-panel";
import { schedulesHref, ViewSwitch, type SchedulesView } from "./view-switch";

/** The generation window, `ScheduleHorizonDays` in the API. */
const HORIZON_DAYS = 14;

type DialogState =
  | { kind: "add"; route: AdminRoute }
  | { kind: "edit"; schedule: Schedule }
  | { kind: "disable" | "delete"; schedule: Schedule };

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex gap-5" data-testid="schedules-loading">
      <div className="h-96 w-59 flex-none animate-pulse rounded-card border border-line bg-surface max-xl:hidden" />
      <div className="flex flex-1 flex-col gap-4">
        {[0, 1, 2].map((i) => (
          <div key={i} className="h-36 animate-pulse rounded-card border border-line bg-surface" />
        ))}
      </div>
    </div>
  );
}

/**
 * /admin/schedules, route view (T1, T7): origin provinces on the left (a
 * select below xl), the selected province's routes with their slots on the
 * right. The province and the view live in the URL. Slot writes report their
 * `sync` on the route group until dismissed or the province changes.
 */
export function SchedulesPage({ province, view }: { province?: string; view: SchedulesView }) {
  const t = useTranslations("trips.schedules");
  const schedules = useSchedules();
  const routes = useAdminRoutes();
  const [dialog, setDialog] = useState<DialogState | null>(null);
  const [sync, setSync] = useState<(SyncState & { province: string }) | null>(null);

  const loaded = schedules.data && routes.data;
  const { pinned, rest } = groupByOriginProvince(routes.data ?? [], schedules.data ?? []);
  const all = [...pinned, ...rest];
  const current = all.find((g) => g.province === province) ?? all[0];
  const selected = current?.province ?? "";
  const byRoute = new Map<string, Schedule[]>();
  for (const s of schedules.data ?? []) {
    byRoute.set(s.route.id, [...(byRoute.get(s.route.id) ?? []), s]);
  }
  const busesWithSlots = busesWithActiveSlots(schedules.data ?? []);
  const shownSync = sync?.province === selected ? sync : null;
  const hrefFor = (p: string) => schedulesHref({ province: p });

  const report = (routeId: string, action: SyncAction, r: SyncReport) => {
    setSync({ routeId, action, report: r, province: selected });
    setDialog(null);
  };

  return (
    <div data-testid="schedules-page" className="flex flex-1 flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
        <p className="text-sm text-muted">{t("subtitle", { days: HORIZON_DAYS })}</p>
      </div>
      <ViewSwitch view={view} province={province} />
      {view === "buses" ? (
        <BusUsageView />
      ) : (
        <div
          aria-busy={!loaded && !schedules.isError && !routes.isError}
          className="flex flex-col gap-4"
        >
          {schedules.isError || routes.isError ? (
            <Alert tone="error">
              <div className="flex flex-wrap items-center gap-3">
                <span>{t("loadError")}</span>
                <Button
                  intent="outline"
                  size="sm"
                  onClick={() => {
                    void schedules.refetch();
                    void routes.refetch();
                  }}
                >
                  {t("retry")}
                </Button>
              </div>
            </Alert>
          ) : !loaded ? (
            <Skeleton />
          ) : !current ? (
            <div
              data-testid="schedules-empty"
              className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
            >
              {t("noRoutes")}
            </div>
          ) : (
            <>
              <div className="xl:hidden">
                <ProvinceSelect
                  current={current}
                  pinned={pinned}
                  rest={rest}
                  selected={selected}
                  hrefFor={hrefFor}
                />
              </div>
              <div className="flex items-start gap-5">
                <div className="max-xl:hidden">
                  <ProvincePanel
                    pinned={pinned}
                    rest={rest}
                    selected={selected}
                    hrefFor={hrefFor}
                  />
                </div>
                <div className="flex min-w-0 flex-1 flex-col gap-4" data-testid="province-detail">
                  <div className="flex flex-wrap items-baseline gap-x-2.5 max-md:hidden">
                    <h2 className="text-xl font-bold">{selected}</h2>
                    <span className="text-xs text-muted">
                      {t("province.summary", {
                        routes: current.routes.length,
                        slots: current.slotCount,
                      })}
                    </span>
                  </div>
                  {current.routes.map((route) => (
                    <RouteGroup
                      key={route.id}
                      route={route}
                      schedules={byRoute.get(route.id) ?? []}
                      sync={shownSync?.routeId === route.id ? shownSync : null}
                      onDismissSync={() => {
                        setSync(null);
                      }}
                      onAdd={() => {
                        setDialog({ kind: "add", route });
                      }}
                      onEdit={(schedule) => {
                        setDialog({ kind: "edit", schedule });
                      }}
                      onDisable={(schedule) => {
                        setDialog({ kind: "disable", schedule });
                      }}
                      onDelete={(schedule) => {
                        setDialog({ kind: "delete", schedule });
                      }}
                      onEnabled={(_, r) => {
                        report(route.id, "enabled", r);
                      }}
                    />
                  ))}
                </div>
              </div>
            </>
          )}
        </div>
      )}
      {dialog?.kind === "add" || dialog?.kind === "edit" ? (
        <SlotDialog
          route={dialog.kind === "add" ? dialog.route : dialog.schedule.route}
          schedule={dialog.kind === "edit" ? dialog.schedule : undefined}
          busesWithSlots={busesWithSlots}
          onClose={() => {
            setDialog(null);
          }}
          onSaved={(action, r, saved) => {
            report(saved.route.id, action, r);
          }}
        />
      ) : null}
      {dialog?.kind === "disable" || dialog?.kind === "delete" ? (
        <ConfirmSlotDialog
          mode={dialog.kind}
          schedule={dialog.schedule}
          onClose={() => {
            setDialog(null);
          }}
          onDone={(r) => {
            report(dialog.schedule.route.id, dialog.kind === "delete" ? "deleted" : "disabled", r);
          }}
        />
      ) : null}
    </div>
  );
}
