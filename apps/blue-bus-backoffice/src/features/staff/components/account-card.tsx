"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { useActivateStaff, useDeactivateStaff, useUpdateStaff } from "../api/use-staff";
import type { StaffMember } from "../types";
import { NAME_MAX } from "../utils/create-staff";
import { accountActions, validateStaffName, type AccountAction } from "../utils/account";
import { writeErrorView, type WriteErrorView } from "../utils/staff";
import { ConfirmStatusDialog } from "./confirm-status-dialog";
import { OneTimePasswordPanel } from "./one-time-password-panel";
import { SetPasswordDialog } from "./set-password-dialog";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

const ROW = "flex flex-col gap-2 md:flex-row md:items-center md:gap-4";
const LABEL = "text-sm font-medium text-muted md:w-28 md:flex-none";
const SIDE_BUTTON = "max-md:h-field max-md:w-full max-md:text-base";

function Row({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div className={cn(ROW, className)}>
      <span className={LABEL}>{label}</span>
      {children}
    </div>
  );
}

function NameRow({ member }: { member: StaffMember }) {
  const t = useTranslations("staff.account");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const inputId = useId();
  const update = useUpdateStaff(member.id);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(member.name);
  const [fieldCode, setFieldCode] = useState<string | null>(null);
  const [error, setError] = useState<WriteErrorView | null>(null);
  const busy = update.isPending;
  const inputRef = useRef<HTMLInputElement>(null);
  const editRef = useRef<HTMLButtonElement>(null);
  const wasEditing = useRef(false);
  // Keyboard focus follows the mode: into the input on edit, back to "แก้ไข" after.
  useEffect(() => {
    if (editing) inputRef.current?.focus();
    else if (wasEditing.current) editRef.current?.focus();
    wasEditing.current = editing;
  }, [editing]);

  const open = () => {
    setDraft(member.name);
    setFieldCode(null);
    setError(null);
    setEditing(true);
  };
  const cancel = () => {
    setEditing(false);
    setFieldCode(null);
    setError(null);
  };
  const save = async () => {
    if (busy) return;
    const check = validateStaffName(draft);
    if (!check.ok) {
      setFieldCode(check.code);
      return;
    }
    setFieldCode(null);
    setError(null);
    if (check.name === member.name) {
      setEditing(false);
      return;
    }
    try {
      await update.mutateAsync({ name: check.name });
      setEditing(false);
    } catch (raw) {
      const apiError = parseApiError(raw);
      const field = apiError.fields.find((f) => f.field === "name");
      if (field) setFieldCode(field.code);
      else setError(writeErrorView(apiError));
    }
  };

  if (!editing) {
    // A1: label | name | "แก้ไข" in one row; A1m: the label above the name,
    // "แก้ไข" at the top right of that block.
    return (
      <div className="flex items-start justify-between gap-3 md:items-center md:gap-4">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 md:flex-row md:items-center md:gap-4">
          <span className={LABEL}>{t("name")}</span>
          <span data-testid="account-name" className="min-w-0 text-base wrap-break-word">
            {member.name}
          </span>
        </div>
        <Button
          ref={editRef}
          intent="outline"
          size="sm"
          data-testid="account-name-edit"
          aria-label={`${t("edit")} ${t("name")}`}
          onClick={open}
          className="flex-none"
        >
          {t("edit")}
        </Button>
      </div>
    );
  }
  const errorId = `${inputId}-error`;
  return (
    <div className="flex flex-col gap-2">
      <form
        data-testid="account-name-form"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
        className={ROW}
      >
        <label htmlFor={inputId} className={LABEL}>
          {t("name")}
        </label>
        <div className="flex min-w-0 flex-1 flex-col gap-2 md:flex-row md:items-center">
          <input
            id={inputId}
            data-testid="account-name-input"
            ref={inputRef}
            autoComplete="off"
            value={draft}
            disabled={busy}
            aria-invalid={fieldCode ? true : undefined}
            aria-describedby={fieldCode ? errorId : undefined}
            onChange={(event) => {
              setDraft(event.target.value);
              setFieldCode(null);
            }}
            onKeyDown={(event) => {
              if (event.key === "Escape") {
                event.preventDefault();
                event.stopPropagation();
                if (!busy) cancel();
              }
            }}
            className="h-field w-full min-w-0 flex-none rounded-field border border-line-strong bg-surface px-3.5 text-base text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand aria-invalid:border-danger-strong md:flex-1"
          />
          <div className="flex flex-col gap-2 md:flex-row">
            <Button
              intent="outline"
              size="sm"
              data-testid="account-name-cancel"
              disabled={busy}
              onClick={cancel}
              className={SIDE_BUTTON}
            >
              {t("cancel")}
            </Button>
            <Button
              type="submit"
              size="sm"
              data-testid="account-name-save"
              disabled={busy}
              aria-busy={busy}
              className={SIDE_BUTTON}
            >
              {busy ? <Spinner /> : null}
              {t("save")}
            </Button>
          </div>
        </div>
      </form>
      {fieldCode ? (
        <p
          id={errorId}
          data-testid="field-error-name"
          className="text-caption text-danger md:pl-32"
        >
          {tRoot(fieldErrorMessageKey(fieldCode), { max: NAME_MAX })}
        </p>
      ) : null}
      {error ? <WriteErrorAlert view={error} locale={locale} testId="account-name-error" /> : null}
    </div>
  );
}

/** The open dialog. A status dialog keeps the action it opened with. */
type AccountDialog = { kind: "password" } | { kind: "status"; action: AccountAction };

/**
 * A1: the "บัญชี" card. Name (inline edit, E), email (read only), password
 * (R1 dialog, then the R2 panel inside the card) and, below a rule, deactivate
 * (X1) or activate (X2). The status shown elsewhere on the page follows the
 * member the hooks write into the query cache. Below md (A1m) the email row,
 * the password label and hint and the rule are hidden (the page header shows
 * the email) and the buttons go full width, the status hint under its button.
 */
export function AccountCard({ member }: { member: StaffMember }) {
  const t = useTranslations("staff.account");
  const deactivate = useDeactivateStaff(member.id);
  const activate = useActivateStaff(member.id);
  const [dialog, setDialog] = useState<AccountDialog | null>(null);
  // Held in this component only: a reload or leaving the page loses it.
  const [resetPassword, setResetPassword] = useState<string | null>(null);
  // The card follows the live status; an open status dialog does not (see `dialog`).
  const action = accountActions(member.status);

  return (
    <section
      data-testid="account-card"
      aria-labelledby="account-card-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <h2 id="account-card-title" className="text-base font-semibold">
        {t("title")}
      </h2>
      {resetPassword ? (
        <OneTimePasswordPanel variant="reset" name={member.name} password={resetPassword} />
      ) : null}
      <NameRow member={member} />
      <Row label={t("email")} className="max-md:hidden">
        <span data-testid="account-email" className="min-w-0 text-base text-muted wrap-anywhere">
          {member.email}
        </span>
      </Row>
      <div className={ROW}>
        <span className={cn(LABEL, "max-md:hidden")}>{t("password")}</span>
        <div className="flex min-w-0 flex-1 flex-col gap-2 md:flex-row md:items-center md:justify-between md:gap-3">
          <span className="text-sm text-muted max-md:hidden">{t("passwordHint")}</span>
          <Button
            intent="outline"
            size="sm"
            data-testid="account-reset-password"
            onClick={() => {
              setResetPassword(null);
              setDialog({ kind: "password" });
            }}
            className={SIDE_BUTTON}
          >
            {t("resetPassword")}
          </Button>
        </div>
      </div>
      <hr className="border-line max-md:hidden" />
      {/* Hint first in reading order; below md the button is drawn above it (A1m). */}
      <div className="flex flex-col-reverse gap-3 md:flex-row md:items-center md:justify-between">
        <p className="text-sm text-muted">
          {action === "deactivate" ? t("deactivateHint") : t("activateHint")}
        </p>
        {action === "deactivate" ? (
          <Button
            intent="danger-outline"
            size="sm"
            data-testid="account-deactivate"
            onClick={() => {
              setDialog({ kind: "status", action: "deactivate" });
            }}
            className={SIDE_BUTTON}
          >
            {t("deactivate")}
          </Button>
        ) : (
          <Button
            size="sm"
            data-testid="account-activate"
            onClick={() => {
              setDialog({ kind: "status", action: "activate" });
            }}
            className={SIDE_BUTTON}
          >
            {t("activate")}
          </Button>
        )}
      </div>
      {dialog?.kind === "password" ? (
        <SetPasswordDialog
          member={member}
          onClose={() => {
            setDialog(null);
          }}
          onDone={(password) => {
            setResetPassword(password);
            setDialog(null);
          }}
        />
      ) : null}
      {dialog?.kind === "status" ? (
        // The captured action: the cache gets the new status before the dialog
        // closes, and the open dialog must not flip to the opposite action.
        <ConfirmStatusDialog
          action={dialog.action}
          member={member}
          onConfirm={() =>
            dialog.action === "deactivate" ? deactivate.mutateAsync() : activate.mutateAsync()
          }
          onClose={() => {
            setDialog(null);
          }}
        />
      ) : null}
    </section>
  );
}
