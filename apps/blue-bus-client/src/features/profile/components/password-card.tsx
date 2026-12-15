"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useForgotPassword } from "@/features/auth";
import type { AuthUser } from "@/features/auth/server";
import { useErrorText } from "@/hooks/use-error-text";
import { parseApiError } from "@/lib/api-error";
import { isAxiosError } from "@/service/api";
import { useChangePassword } from "../api/profile-api";
import type { PasswordInput } from "../types";
import { PASSWORD_MAX, PASSWORD_MIN, passwordSchema } from "../utils/schemas";

const FIELD_LIMITS = { newPassword: { min: PASSWORD_MIN, max: PASSWORD_MAX } };
const FORM_FIELDS = ["currentPassword", "newPassword"] as const;
const EMPTY: PasswordInput = { currentPassword: "", newPassword: "" };

/** An error to show above the form: an API code, plus wait minutes for a 429. */
interface Failure {
  code: string;
  minutes?: number | undefined;
}

/** Whole minutes from a 429's `Retry-After` seconds (rounded up), if present. */
function retryMinutes(error: unknown): number | undefined {
  if (!isAxiosError(error)) return undefined;
  const raw: unknown = error.response?.headers["retry-after"];
  const seconds = typeof raw === "string" || typeof raw === "number" ? Number(raw) : NaN;
  if (!Number.isFinite(seconds) || seconds <= 0) return undefined;
  return Math.max(1, Math.ceil(seconds / 60));
}

function failureOf(error: unknown): Failure {
  const { code } = parseApiError(error);
  return code === "RATE_LIMITED" ? { code, minutes: retryMinutes(error) } : { code };
}

function FailureAlert({ failure }: { failure: Failure }) {
  const t = useTranslations("profile.password");
  const { formError } = useErrorText();
  const text =
    failure.code === "RATE_LIMITED" && failure.minutes !== undefined
      ? t("rateLimited", { minutes: failure.minutes })
      : formError(failure.code);
  return (
    <Alert tone="error" data-testid="form-error" data-error-code={failure.code}>
      {text}
    </Alert>
  );
}

function ShowToggle({
  shown,
  onToggle,
  controls,
  label,
}: {
  shown: boolean;
  onToggle: () => void;
  controls: string;
  label: string;
}) {
  const t = useTranslations("profile.password");
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-label={`${shown ? t("hide") : t("show")} ${label}`}
      aria-controls={controls}
      aria-pressed={shown}
      className="min-h-touch rounded-field px-3 text-sm text-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-brand"
    >
      {shown ? t("hide") : t("show")}
    </button>
  );
}

function ChangePasswordForm() {
  const t = useTranslations("profile.password");
  const { fieldError } = useErrorText(FIELD_LIMITS);
  const { mutateAsync } = useChangePassword();
  const [shown, setShown] = useState({ currentPassword: false, newPassword: false });
  const [failure, setFailure] = useState<Failure | null>(null);
  const [done, setDone] = useState(false);
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<PasswordInput>({
    resolver: zodResolver(passwordSchema),
    defaultValues: EMPTY,
  });

  useEffect(() => {
    if (isDirty) setDone(false);
  }, [isDirty]);

  const onValid = async (values: PasswordInput) => {
    setFailure(null);
    setDone(false);
    try {
      await mutateAsync(values);
      reset(EMPTY);
      setShown({ currentPassword: false, newPassword: false });
      setDone(true);
    } catch (error) {
      const apiError = parseApiError(error);
      if (apiError.code === "CURRENT_PASSWORD_INVALID") {
        // Also reached when the password changed meanwhile, so the text
        // stays neutral (no accusation) and sits on the field.
        setError("currentPassword", { type: "server", message: apiError.code });
        return;
      }
      let allShown = apiError.fields.length > 0;
      for (const { field, code } of apiError.fields) {
        const target = FORM_FIELDS.find((name) => name === field);
        if (target) setError(target, { type: "server", message: code });
        else allShown = false;
      }
      if (!allShown) setFailure(failureOf(error));
    }
  };

  const toggle = (name: keyof typeof shown) => {
    setShown((prev) => ({ ...prev, [name]: !prev[name] }));
  };

  return (
    <>
      <p className="-mt-2 text-sm text-muted">{t("subtitle")}</p>
      {failure ? <FailureAlert failure={failure} /> : null}
      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="password-current"
          field="currentPassword"
          type={shown.currentPassword ? "text" : "password"}
          autoComplete="current-password"
          label={t("current")}
          error={fieldError("currentPassword", errors.currentPassword)}
          suffix={
            <ShowToggle
              shown={shown.currentPassword}
              onToggle={() => {
                toggle("currentPassword");
              }}
              controls="password-current"
              label={t("current")}
            />
          }
          {...register("currentPassword")}
        />
        <TextField
          id="password-new"
          field="newPassword"
          type={shown.newPassword ? "text" : "password"}
          autoComplete="new-password"
          label={t("new")}
          hint={t("newHint")}
          error={fieldError("newPassword", errors.newPassword)}
          suffix={
            <ShowToggle
              shown={shown.newPassword}
              onToggle={() => {
                toggle("newPassword");
              }}
              controls="password-new"
              label={t("new")}
            />
          }
          {...register("newPassword")}
        />
        <div className="flex items-center justify-end gap-3">
          {done ? (
            <span role="status" className="text-sm text-success-foreground">
              {t("changed")}
            </span>
          ) : null}
          <Button type="submit" data-testid="password-submit" disabled={isSubmitting}>
            {t("submit")}
          </Button>
        </div>
      </form>
    </>
  );
}

function SetPasswordLink({ email }: { email: string }) {
  const t = useTranslations("profile.password");
  const { mutateAsync } = useForgotPassword();
  const [pending, setPending] = useState(false);
  const [sent, setSent] = useState(false);
  const [failure, setFailure] = useState<Failure | null>(null);

  const send = async () => {
    setFailure(null);
    setPending(true);
    try {
      await mutateAsync({ email });
      setSent(true);
    } catch (error) {
      setFailure(failureOf(error));
    } finally {
      setPending(false);
    }
  };

  return (
    <>
      <Alert tone="info">{t("googleNote")}</Alert>
      <p className="text-sm text-muted">{t("sendTo", { email })}</p>
      {failure ? <FailureAlert failure={failure} /> : null}
      <div className="flex items-center justify-end gap-3">
        {sent ? (
          <span role="status" className="text-sm text-success-foreground">
            {t("sent")}
          </span>
        ) : null}
        <Button
          type="button"
          data-testid="password-send-link"
          disabled={pending || sent}
          onClick={() => {
            void send();
          }}
        >
          {t("send")}
        </Button>
      </div>
    </>
  );
}

/**
 * "Password" card of /account. An account with a password changes it here
 * (other devices are signed out by the API); a Google-only account gets a
 * set-password link by email instead, through the ordinary reset flow.
 */
export function PasswordCard({ user }: { user: AuthUser }) {
  const t = useTranslations("profile.password");
  return (
    <section className="flex flex-col gap-4 rounded-card border border-line bg-surface p-5">
      <h2 className="text-lg font-semibold">{user.hasPassword ? t("title") : t("setTitle")}</h2>
      {user.hasPassword ? <ChangePasswordForm /> : <SetPasswordLink email={user.email} />}
    </section>
  );
}
