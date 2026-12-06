"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { writeErrorView, type WriteErrorView } from "../utils/staff";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

export interface ConfirmRemoveDialogProps {
  title: string;
  body: string;
  hint?: string;
  /** The removal; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the removal succeeded. */
  onClose: () => void;
  testId: string;
}

/**
 * S5 left and middle: confirm removing a home station or a trip. "ยกเลิก" is
 * focused first. A failure stays in the dialog (the hooks have refetched).
 */
export function ConfirmRemoveDialog({
  title,
  body,
  hint,
  onConfirm,
  onClose,
  testId,
}: ConfirmRemoveDialogProps) {
  const t = useTranslations("staff.trips");
  const locale = useLocale() as Locale;
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<WriteErrorView | null>(null);

  const confirm = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      await onConfirm();
      onClose();
    } catch (raw) {
      setError(writeErrorView(parseApiError(raw)));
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
    >
      <h2 id={titleId} className="text-lg font-bold">
        {title}
      </h2>
      <p id={bodyId} className="text-sm leading-relaxed">
        {body}
      </p>
      {hint ? <p className="text-caption text-muted">{hint}</p> : null}
      {error ? <WriteErrorAlert view={error} locale={locale} testId={`${testId}-error`} /> : null}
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
          {t("removeConfirm")}
        </Button>
        <Button ref={cancelRef} intent="outline" size="lg" disabled={busy} onClick={onClose}>
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
