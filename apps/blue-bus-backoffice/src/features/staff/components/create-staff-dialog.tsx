"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { useCreateStaff } from "../api/use-staff";
import { rememberOneTimePassword } from "../store/one-time-password";
import type { StaffPreset } from "../types";
import {
  createStaffSchema,
  createStaffSubmitErrors,
  NAME_MAX,
  PASSWORD_MAX,
  PASSWORD_MIN,
  type CreateStaffFormInput,
  type CreateStaffFormOutput,
} from "../utils/create-staff";
import { generateStaffPassword } from "../utils/generate-password";
import { PasswordField } from "./password-field";
import { Spinner } from "./spinner";

const PRESETS: readonly StaffPreset[] = ["checker", "supervisor"];

export interface CreateStaffDialogProps {
  onClose: () => void;
  /** The account exists and its one-time password is stored; go to its page. */
  onCreated: (staffId: string) => void;
}

/**
 * C1 (P2): name, email, preset and a generated initial password. The password
 * stays in form state; on success it goes only to the one-time store, keyed by
 * the new staff ID, and the caller navigates to that staff page.
 */
export function CreateStaffDialog({ onClose, onCreated }: CreateStaffDialogProps) {
  const t = useTranslations("staff.create");
  const tPreset = useTranslations("staff.preset");
  const tPassword = useTranslations("staff.password");
  const tRoot = useTranslations();
  const titleId = useId();
  const radioName = useId();
  const nameRef = useRef<HTMLInputElement>(null);
  const create = useCreateStaff();
  const [rootCode, setRootCode] = useState<string | null>(null);
  // Created once per opening: the dialog is mounted to open and unmounted to close.
  const [initialPassword] = useState(generateStaffPassword);
  const busy = create.isPending;
  const {
    register,
    handleSubmit,
    setError,
    setValue,
    watch,
    clearErrors,
    formState: { errors },
  } = useForm<CreateStaffFormInput, unknown, CreateStaffFormOutput>({
    resolver: zodResolver(createStaffSchema),
    defaultValues: { name: "", email: "", preset: "checker", password: initialPassword },
  });
  const password = watch("password");
  const preset = watch("preset");
  const { ref: nameFormRef, ...nameProps } = register("name");

  const limits = {
    name: { max: NAME_MAX },
    password: { min: PASSWORD_MIN, max: PASSWORD_MAX },
  };
  const fieldText = (
    field: keyof CreateStaffFormInput,
    code: string | undefined,
  ): string | undefined => {
    if (!code) return undefined;
    if (code === "EMAIL_TAKEN") return tRoot(errorMessageKey(code));
    return tRoot(
      fieldErrorMessageKey(code),
      field === "name" || field === "password" ? limits[field] : {},
    );
  };

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setRootCode(null);
    try {
      const member = await create.mutateAsync(values);
      rememberOneTimePassword(member.id, values.password);
      onCreated(member.id);
    } catch (raw) {
      const result = createStaffSubmitErrors(parseApiError(raw));
      for (const [field, code] of Object.entries(result.fields)) {
        setError(field as keyof CreateStaffFormInput, { type: "server", message: code });
      }
      setRootCode(result.rootCode);
    }
  });

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={nameRef}
      labelledBy={titleId}
      testId="create-staff-dialog"
      className="lg:w-130"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title")}
      </h2>
      <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-3.5">
        <TextField
          {...nameProps}
          ref={(el) => {
            nameFormRef(el);
            nameRef.current = el;
          }}
          id="create-staff-name"
          field="name"
          label={t("name")}
          autoComplete="off"
          disabled={busy}
          error={fieldText("name", errors.name?.message)}
        />
        <TextField
          {...register("email")}
          id="create-staff-email"
          field="email"
          type="email"
          label={t("email")}
          hint={t("emailHint")}
          autoComplete="off"
          autoCapitalize="off"
          disabled={busy}
          error={fieldText("email", errors.email?.message)}
        />
        <fieldset disabled={busy} className="flex min-w-0 flex-col gap-1.5">
          <legend className="float-left mb-1.5 w-full text-sm font-medium">{t("preset")}</legend>
          <div className="clear-left flex flex-col gap-2 md:flex-row md:gap-2.5">
            {PRESETS.map((value) => (
              <label
                key={value}
                className="grid min-h-14 flex-1 cursor-pointer grid-cols-[auto_1fr] content-start gap-x-2.5 gap-y-0.5 rounded-field border border-divider bg-surface px-3.5 py-2.5 has-checked:border-brand has-checked:bg-[#f5f8ff] has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand"
              >
                <input
                  type="radio"
                  name={radioName}
                  value={value}
                  checked={preset === value}
                  data-testid={`preset-${value}`}
                  onChange={() => {
                    setValue("preset", value);
                    clearErrors("preset");
                  }}
                  className="row-span-2 mt-0.5 size-4.5 accent-brand focus-visible:outline-none"
                />
                <span className="text-lead font-semibold">{tPreset(value)}</span>
                <span className="text-caption text-muted">
                  {value === "supervisor" ? t("supervisorHint") : t("checkerHint")}
                </span>
              </label>
            ))}
          </div>
          {errors.preset ? (
            <p data-testid="field-error-preset" className="text-caption text-danger">
              {fieldText("preset", errors.preset.message)}
            </p>
          ) : null}
        </fieldset>
        <PasswordField
          id="create-staff-password"
          label={tPassword("label")}
          value={password}
          disabled={busy}
          error={fieldText("password", errors.password?.message)}
          onChange={(value) => {
            setValue("password", value, { shouldDirty: true });
            clearErrors("password");
          }}
        />
        {rootCode ? (
          <Alert tone="error" data-testid="create-staff-error">
            {tRoot(errorMessageKey(rootCode))}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="create-staff-submit"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {busy ? <Spinner /> : null}
            {t("submit")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="create-staff-cancel"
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
