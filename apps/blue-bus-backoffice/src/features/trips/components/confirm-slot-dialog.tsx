"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { parseApiError } from "@/lib/api-error";
import { routeLabel } from "@/lib/station-label";
import { useDeleteSchedule, useUpdateSchedule } from "../api/use-schedules";
import { useScheduleText } from "../hooks/use-schedule-text";
import type { Schedule, SyncReport } from "../types";
import { toggleInput } from "../utils/slot-form";
import { weekdaysLabel } from "../utils/timetable";
import { Spinner } from "./spinner";

export interface ConfirmSlotDialogProps {
  mode: "disable" | "delete";
  schedule: Schedule;
  /** "ยกเลิก", Esc or the backdrop. */
  onClose: () => void;
  /** The write succeeded: its report goes to the route group. */
  onDone: (report: SyncReport) => void;
}

/**
 * T4: switching a slot off, or deleting it, removes its unbooked trips, so it
 * asks first. "ยกเลิก" is focused. A failure stays in the dialog (the list has
 * refetched).
 */
export function ConfirmSlotDialog({ mode, schedule, onClose, onDone }: ConfirmSlotDialogProps) {
  const t = useTranslations("trips.schedules.confirm");
  const tSlot = useTranslations("trips.schedules.slot");
  const tRoot = useTranslations();
  const text = useScheduleText();
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const update = useUpdateSchedule(schedule.id);
  const remove = useDeleteSchedule();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const testId = `confirm-${mode}-dialog`;

  const confirm = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      const report =
        mode === "delete"
          ? await remove.mutateAsync(schedule.id)
          : (await update.mutateAsync(toggleInput(schedule, false))).sync;
      onDone(report);
    } catch (raw) {
      setError(text.writeError(parseApiError(raw)));
      setBusy(false);
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId={testId}
      className="lg:w-110"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {mode === "delete" ? t("deleteTitle") : t("disableTitle")}
      </h2>
      <p className="text-sm leading-normal text-muted tabular-nums">
        {schedule.departureTime} → {schedule.arrivalTime}
        {schedule.arrivesNextDay ? ` ${tSlot("nextDay")}` : ""} ·{" "}
        {weekdaysLabel(schedule.weekdays, tRoot)}
        <br />
        {routeLabel(schedule.route.origin, schedule.route.destination, text.locale)}
      </p>
      <p id={bodyId} className="text-sm leading-relaxed">
        {t("body")}
      </p>
      {mode === "delete" ? <p className="text-caption text-muted">{t("deleteHint")}</p> : null}
      {error ? (
        <Alert tone="error" data-testid={`${testId}-error`}>
          {error}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent="danger-solid"
          data-testid={`${testId}-confirm`}
          disabled={busy}
          aria-busy={busy}
          onClick={() => void confirm()}
        >
          {busy ? <Spinner /> : null}
          {mode === "delete" ? t("delete") : t("disable")}
        </Button>
        <Button ref={cancelRef} intent="outline" size="lg" disabled={busy} onClick={onClose}>
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
