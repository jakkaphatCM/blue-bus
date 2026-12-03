"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { signOut } from "next-auth/react";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { TextField } from "@/components/text-field";
import { parseApiError } from "@/lib/api-error";
import { clearCheckoutDraft } from "@/lib/checkout-draft-key";
import { useResetPassword } from "../api/password-reset";
import { useErrorText } from "@/hooks/use-error-text";
import { FIELD_LIMITS, resetSchema, type ResetInput } from "../utils/schemas";
import { applyFieldErrors } from "../utils/server-errors";
import { AuthHeading } from "./auth-heading";
import { StatusCard } from "./status-card";

function BrokenLinkIcon() {
  return (
    <svg
      width="28"
      height="28"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M10 14a3.5 3.5 0 0 0 5 0l3-3a3.5 3.5 0 0 0-5-5l-.5.5" />
      <path d="M14 10a3.5 3.5 0 0 0-5 0l-3 3a3.5 3.5 0 0 0 5 5l.5-.5" />
      <path d="M4 4l16 16" />
    </svg>
  );
}

/** `code` is the API error that refused the token; none for a missing token. */
function InvalidLink({ code }: { code?: string | undefined }) {
  const t = useTranslations("auth.reset");
  return (
    <StatusCard iconTone="danger" icon={<BrokenLinkIcon />} title={t("invalidTitle")}>
      <p
        data-testid="form-error"
        data-error-code={code}
        role="alert"
        className="text-lead leading-relaxed text-muted"
      >
        {t("invalidBody")}
      </p>
      <Link href="/forgot-password" className={buttonVariants({ size: "lg", block: true })}>
        {t("requestNewLink")}
      </Link>
    </StatusCard>
  );
}

const RESET_NOTICE_URL = "/login?reset=1";

export interface ResetPasswordFormProps {
  /** `?token=` from the emailed link; missing means the link is broken. */
  token?: string;
}

export function ResetPasswordForm({ token }: ResetPasswordFormProps) {
  const t = useTranslations("auth.reset");
  const { fieldError, formError } = useErrorText(FIELD_LIMITS);
  const reset = useResetPassword();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<ResetInput>({ resolver: zodResolver(resetSchema) });

  if (!token) return <InvalidLink />;

  const apiError = reset.isError ? parseApiError(reset.error) : undefined;
  const tokenRejected =
    apiError?.code === "RESET_TOKEN_INVALID" || apiError?.fields.some((f) => f.field === "token");
  if (tokenRejected) return <InvalidLink code={apiError?.code} />;

  const onValid = ({ password }: ResetInput) => {
    reset.mutate(
      { token, password },
      {
        // D18: back to sign-in with the "password updated" notice. The reset
        // revoked every API session, so always sign out first — otherwise a
        // signed-in visitor's cookie makes the proxy bounce /login to / with a
        // dead session. Don't branch on useSession(): it can still be
        // "loading" right after the reset link opens. For a visitor who is
        // not signed in, signOut only clears cookies and redirects.
        onSuccess: () => {
          clearCheckoutDraft();
          void signOut({ redirectTo: RESET_NOTICE_URL });
        },
        onError: (error) => {
          const parsed = parseApiError(error);
          if (parsed.code === "RESET_TOKEN_INVALID") return;
          if (!applyFieldErrors(parsed, ["password"], setError)) {
            setError("root", { type: "server", message: parsed.code });
          }
        },
      },
    );
  };

  const rootCode = errors.root?.message;
  return (
    <>
      <AuthHeading title={t("title")} />
      {rootCode ? (
        <Alert tone="error" data-testid="form-error" data-error-code={rootCode}>
          {formError(rootCode)}
        </Alert>
      ) : null}
      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="reset-password"
          field="password"
          type="password"
          autoComplete="new-password"
          label={t("password")}
          hint={t("passwordHint")}
          error={fieldError("password", errors.password)}
          {...register("password")}
        />
        <Alert tone="info" className="text-caption">
          {t("signOutNotice")}
        </Alert>
        <Button
          type="submit"
          size="lg"
          block
          data-testid="reset-submit"
          disabled={reset.isPending || reset.isSuccess}
        >
          {t("submit")}
        </Button>
      </form>
    </>
  );
}
