"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { blockReasonKey } from "@/lib/catalogue-block";
import { useDeleteStation, useSetStationActive } from "../api/use-stations";
import type { StationDetail } from "../types";
import { blockCount } from "../utils/station-status";
import { ConfirmStationDialog, type StationAction } from "./confirm-station-dialog";

export type StationDialog = StationAction;

const FULL = "w-full max-md:h-field max-md:text-base";

/**
 * The card's content: deactivate (or activate), then delete. A blocked action
 * says why, with its count, and its button is disabled. `onOpen` asks for the
 * confirm dialog of an allowed action.
 */
export function StationStatusPanel({
  station,
  onOpen,
}: {
  station: StationDetail;
  onOpen: (dialog: StationDialog) => void;
}) {
  const t = useTranslations("stations.statusCard");
  const tRoot = useTranslations();
  const reasonText = (reason: string | null) =>
    tRoot(blockReasonKey(reason), { count: blockCount(station, reason) });
  const { deactivate, delete: del } = station;

  return (
    <>
      {station.status === "active" ? (
        <>
          {deactivate.allowed ? (
            <p className="text-sm leading-normal text-muted">{t("deactivateHint")}</p>
          ) : (
            <Alert tone="warn" role="note" data-testid="station-deactivate-blocked">
              {t("cannotDeactivate", { reason: reasonText(deactivate.reason) })}
            </Alert>
          )}
          <Button
            intent="danger-outline"
            data-testid="station-deactivate"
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
            data-testid="station-activate"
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
        {del.allowed ? null : <p data-testid="station-delete-blocked">{reasonText(del.reason)}</p>}
        {!del.allowed && del.reason === "home_station" && del.homeStaff.length > 0 ? (
          <ul data-testid="station-home-staff" className="flex flex-col gap-0.5">
            {del.homeStaff.map((member) => (
              <li key={member.id}>
                <Link
                  href={`/admin/staff/${member.id}`}
                  className="inline-flex min-h-touch items-center font-semibold text-brand"
                >
                  {member.name}
                </Link>
              </li>
            ))}
          </ul>
        ) : null}
      </div>
      <Button
        intent="danger-outline"
        data-testid="station-delete"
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
export function StationStatusCard({
  station,
  onDeleted,
}: {
  station: StationDetail;
  /** The station is gone: leave its page. */
  onDeleted: () => void;
}) {
  const t = useTranslations("stations.statusCard");
  const setActive = useSetStationActive(station.id);
  const remove = useDeleteStation(station.id);
  // The captured action: the cache gets the new status before the dialog
  // closes, and the open dialog must not flip to the opposite action.
  const [dialog, setDialog] = useState<StationDialog | null>(null);

  const run = async (action: StationDialog): Promise<void> => {
    if (action === "delete") {
      await remove.mutateAsync();
      onDeleted();
      return;
    }
    await setActive.mutateAsync(action === "activate");
  };

  return (
    <section
      data-testid="station-status-card"
      aria-labelledby="station-status-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <h2 id="station-status-title" className="text-base font-semibold">
        {t("title")}
      </h2>
      <StationStatusPanel station={station} onOpen={setDialog} />
      {dialog ? (
        <ConfirmStationDialog
          action={dialog}
          station={station}
          onConfirm={() => run(dialog)}
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
    </section>
  );
}
