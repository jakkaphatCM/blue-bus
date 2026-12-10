"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { useSetStaffPassword } from "../api/use-staff";
import type { StaffMember } from "../types";
import { PASSWORD_MAX, PASSWORD_MIN, staffPasswordSchema } from "../utils/create-staff";
import { generateStaffPassword } from "../utils/generate-password";
import { writeErrorView, type WriteErrorView } from "../utils/staff";
import { PasswordField } from "./password-field";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

export interface SetPasswordDialogProps {
  member: StaffMember;
  onClose: () => void;
  /** The password is set. It comes from this form, never from the API answer. */
  onDone: (password: string) => void;
}

/** R1: the warning, then the P2 field. The new password stays in form state until `onDone`. */
export function SetPasswordDialog({ member, onClose, onDone }: SetPasswordDialogProps) {
  const t = useTranslations("staff.account.reset");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const set = useSetStaffPassword(member.id);
  // Created once per opening: the dialog is mounted to open and unmounted to close.
  const [password, setPassword] = useState(generateStaffPassword);
  const [fieldCode, setFieldCode] = useState<string | null>(null);
  const [error, setError] = useState<WriteErrorView | null>(null);
  const busy = set.isPending;

  const submit = async () => {
    if (busy) return;
    setError(null);
    const check = staffPasswordSchema.safeParse(password);
    if (!check.success) {
      setFieldCode(check.error.issues[0]?.message ?? "INVALID_VALUE");
      return;
    }
    setFieldCode(null);
    try {
      await set.mutateAsync(password);
      onDone(password);
    } catch (raw) {
      const apiError = parseApiError(raw);
      const field = apiError.fields.find((f) => f.field === "password");
      if (field) setFieldCode(field.code);
      else setError(writeErrorView(apiError));
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="set-password-dialog"
      className="lg:w-130"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title", { name: member.name })}
      </h2>
      {/* R1: the amber note, like the page's inactive notice. Context, not an alert. */}
      <Alert tone="warn" role="note" id={bodyId} data-testid="set-password-warning">
        {t("warning", { name: member.name })}
      </Alert>
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-3.5"
      >
        <PasswordField
          id="set-password"
          label={t("label")}
          value={password}
          disabled={busy}
          error={
            fieldCode
              ? tRoot(fieldErrorMessageKey(fieldCode), { min: PASSWORD_MIN, max: PASSWORD_MAX })
              : undefined
          }
          onChange={(value) => {
            setPassword(value);
            setFieldCode(null);
          }}
        />
        {error ? (
          <WriteErrorAlert view={error} locale={locale} testId="set-password-error" />
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="set-password-submit"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {busy ? <Spinner /> : null}
            {t("submit")}
          </Button>
          <Button
            ref={cancelRef}
            intent="outline"
            size="lg"
            data-testid="set-password-cancel"
            disabled={busy}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}
