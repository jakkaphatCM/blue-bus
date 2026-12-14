"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { catalogueBlockReason } from "@/lib/catalogue-block";
import type { BusDetail } from "../types";
import { busBlockCount, busBlockReasonKey, splitUpcomingTrips } from "../utils/bus-status";
import { Spinner } from "./spinner";

export type BusAction = "deactivate" | "activate" | "delete";

export interface ConfirmBusDialogProps {
  action: BusAction;
  bus: BusDetail;
  /** The write; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the write succeeded. */
  onClose: () => void;
}

/** What the deactivation leaves behind: one line per group the bus still has. */
function DeactivateEffects({ bus }: { bus: BusDetail }) {
  const t = useTranslations("buses.dialog.deactivate");
  const { booked, movable } = splitUpcomingTrips(bus.upcomingTrips);
  const groups = [
    { key: "schedules", count: bus.activeSchedules.length },
    { key: "booked", count: booked.length },
    { key: "movable", count: movable.length },
  ] as const;
  return (
    <ul className="m-0 flex list-disc flex-col gap-1 pl-5 text-sm leading-relaxed">
      <li>{t("body")}</li>
      {groups
        .filter((g) => g.count > 0)
        .map((g) => (
          <li key={g.key} data-testid={`bus-deactivate-${g.key}`}>
            {t.rich(g.key, {
              count: g.count,
              b: (chunks) => <b className="tabular-nums">{chunks}</b>,
            })}
          </li>
        ))}
    </ul>
  );
}

/**
 * Confirms a deactivate, activate or delete. "ยกเลิก" is focused first. A
 * refusal stays in the dialog with the server's reason in bus wording; the
 * hooks have refetched the bus by then, so the card behind shows it too.
 */
export function ConfirmBusDialog({ action, bus, onConfirm, onClose }: ConfirmBusDialogProps) {
  const t = useTranslations(`buses.dialog.${action}`);
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  // Refused (409) or gone (404): sending it again cannot help. A network error may retry.
  const refused = error !== null && (error.status === 404 || error.status === 409);

  const errorText = (() => {
    if (!error) return null;
    const reason = catalogueBlockReason(error);
    if (reason) {
      const count = busBlockCount(bus, reason);
      return tRoot(busBlockReasonKey(reason, count), { count });
    }
    return tRoot(errorMessageKey(error.code));
  })();

  const confirm = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      await onConfirm();
      onClose();
    } catch (raw) {
      setError(parseApiError(raw));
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
      testId={`bus-${action}-dialog`}
    >
      <h2 id={titleId} className="text-xl font-bold wrap-anywhere">
        {t.rich("title", { name: () => bus.plate })}
      </h2>
      <div id={bodyId}>
        {action === "deactivate" ? (
          <DeactivateEffects bus={bus} />
        ) : (
          <p className="text-sm leading-relaxed">{t("body")}</p>
        )}
      </div>
      {action === "deactivate" ? (
        <p className="text-caption text-muted">{t("reversible")}</p>
      ) : null}
      {errorText ? (
        <Alert tone="error" data-testid={`bus-${action}-error`}>
          {errorText}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent={action === "activate" ? "primary" : "danger-solid"}
          data-testid={`bus-${action}-confirm`}
          disabled={busy || refused}
          aria-busy={busy}
          onClick={() => void confirm()}
        >
          {busy ? <Spinner /> : null}
          {t("confirm")}
        </Button>
        <Button
          ref={cancelRef}
          intent="outline"
          size="lg"
          data-testid={`bus-${action}-cancel`}
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
