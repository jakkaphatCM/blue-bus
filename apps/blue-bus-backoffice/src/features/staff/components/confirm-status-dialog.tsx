"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import type { StaffMember } from "../types";
import type { AccountAction } from "../utils/account";
import { writeErrorView, type WriteErrorView } from "../utils/staff";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

export interface ConfirmStatusDialogProps {
  action: AccountAction;
  member: StaffMember;
  /** The status change; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the change succeeded. */
  onClose: () => void;
}

/**
 * X1 (deactivate: the three consequences, a solid danger button) and the short
 * activate confirm. "ยกเลิก" is focused first. A failure stays in the dialog.
 */
export function ConfirmStatusDialog({
  action,
  member,
  onConfirm,
  onClose,
}: ConfirmStatusDialogProps) {
  const t = useTranslations(
    action === "deactivate" ? "staff.account.deactivateDialog" : "staff.account.activateDialog",
  );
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
      testId={`${action}-dialog`}
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title", { name: member.name })}
      </h2>
      <div id={bodyId} className="text-sm leading-relaxed">
        {action === "deactivate" ? (
          <ul className="list-disc space-y-1 pl-5">
            <li>{t("bullet1")}</li>
            <li>{t("bullet2")}</li>
            <li>{t("bullet3")}</li>
          </ul>
        ) : (
          <p>{t("body")}</p>
        )}
      </div>
      {error ? <WriteErrorAlert view={error} locale={locale} testId={`${action}-error`} /> : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent={action === "deactivate" ? "danger-solid" : "primary"}
          data-testid={`${action}-confirm`}
          disabled={busy}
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
          data-testid={`${action}-cancel`}
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
