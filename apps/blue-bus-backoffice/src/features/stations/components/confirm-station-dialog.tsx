"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { blockReasonKey, catalogueBlockReason } from "@/lib/catalogue-block";
import type { Locale } from "@/lib/format-date";
import { stationLabel } from "@/lib/station-label";
import type { StationDetail } from "../types";
import { blockCount } from "../utils/station-status";
import { Spinner } from "./spinner";

export type StationAction = "deactivate" | "activate" | "delete";

export interface ConfirmStationDialogProps {
  action: StationAction;
  station: StationDetail;
  /** The write; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the write succeeded. */
  onClose: () => void;
}

/** The refusal in words: a catalogue block names its reason, counted on the refetched station. */
function useRefusalText(error: ApiError | null, station: StationDetail): string | null {
  const t = useTranslations("stations.errors");
  const tRoot = useTranslations();
  if (!error) return null;
  const reason = catalogueBlockReason(error);
  if (reason) return tRoot(blockReasonKey(reason), { count: blockCount(station, reason) });
  const message = tRoot(errorMessageKey(error.code));
  return error.status === 404 || error.status === 409 ? t("withRefresh", { message }) : message;
}

/**
 * Confirms a deactivate, activate or delete. "ยกเลิก" is focused first. A
 * refusal stays in the dialog with the server's reason; the hooks have
 * refetched the station by then, so the card behind shows the new state too.
 */
export function ConfirmStationDialog({
  action,
  station,
  onConfirm,
  onClose,
}: ConfirmStationDialogProps) {
  const t = useTranslations(`stations.dialog.${action}`);
  const locale = useLocale() as Locale;
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const errorText = useRefusalText(error, station);
  // Refused (409) or gone (404): sending it again cannot help. A network error may retry.
  const refused = error !== null && (error.status === 404 || error.status === 409);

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
      testId={`station-${action}-dialog`}
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title", { name: stationLabel(station, locale) })}
      </h2>
      <p id={bodyId} className="text-sm leading-relaxed">
        {t("body")}
      </p>
      {errorText ? (
        <Alert tone="error" data-testid={`station-${action}-error`}>
          {errorText}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent={action === "activate" ? "primary" : "danger-solid"}
          data-testid={`station-${action}-confirm`}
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
          data-testid={`station-${action}-cancel`}
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
