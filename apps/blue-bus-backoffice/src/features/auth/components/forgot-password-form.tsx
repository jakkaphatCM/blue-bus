"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { parseApiError } from "@/lib/api-error";
import { useForgotPassword } from "../api/password-reset";
import { useErrorText } from "../hooks/use-error-text";
import { forgotSchema, type ForgotInput } from "../utils/schemas";
import { applyFieldErrors } from "../utils/server-errors";
import { AuthHeading } from "./auth-heading";
import { BackToLoginLink } from "./back-to-login-link";
import { StatusCard } from "./status-card";

function MailIcon() {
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
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="M3 7l9 6 9-6" />
    </svg>
  );
}

export function ForgotPasswordForm() {
  const t = useTranslations("auth.forgot");
  const { fieldError, formError } = useErrorText();
  const forgot = useForgotPassword();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<ForgotInput>({ resolver: zodResolver(forgotSchema) });

  const onValid = (input: ForgotInput) => {
    forgot.mutate(input, {
      onError: (error) => {
        const apiError = parseApiError(error);
        if (!applyFieldErrors(apiError, ["email"], setError)) {
          setError("root", { type: "server", message: apiError.code });
        }
      },
    });
  };

  // The API answers 202 whether or not the email has an account, so the
  // sent state never reveals which emails are registered.
  if (forgot.isSuccess) {
    return (
      <>
        <BackToLoginLink />
        <StatusCard
          data-testid="forgot-sent"
          role="status"
          iconTone="brand"
          icon={<MailIcon />}
          title={t("sentTitle")}
        >
          <p className="text-lead leading-relaxed text-muted">
            {t("sent", { email: forgot.variables.email })}
          </p>
          <p className="rounded-lg bg-page px-3 py-2.5 text-caption leading-relaxed text-muted">
            {t("sentNote")}
          </p>
          <Link href="/login" className="inline-flex min-h-touch items-center text-lead">
            {t("backToLogin")}
          </Link>
        </StatusCard>
      </>
    );
  }

  const rootCode = errors.root?.message;
  return (
    <>
      <BackToLoginLink />
      <AuthHeading title={t("title")} subtitle={t("subtitle")} />
      {rootCode ? (
        <Alert tone="error" data-testid="form-error" data-error-code={rootCode}>
          {formError(rootCode)}
        </Alert>
      ) : null}
      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="forgot-email"
          field="email"
          type="email"
          autoComplete="email"
          label={t("email")}
          error={fieldError("email", errors.email)}
          {...register("email")}
        />
        <Button
          type="submit"
          size="lg"
          block
          data-testid="forgot-submit"
          disabled={forgot.isPending}
        >
          {t("submit")}
        </Button>
      </form>
    </>
  );
}
