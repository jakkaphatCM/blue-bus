"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { signIn } from "next-auth/react";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { Phrases } from "@/components/phrases";
import { TextField } from "@/components/text-field";
import { useErrorText } from "../hooks/use-error-text";
import { safeCallbackUrl } from "../utils/callback-url";
import type { LoginNotice } from "../utils/error-messages";
import { loginSchema, type LoginInput } from "../utils/schemas";
import { AuthHeading } from "./auth-heading";

export interface LoginFormProps {
  /** Raw `?callbackUrl=`; sanitized before any redirect. */
  callbackUrl?: string;
  /** Alert for the page's `?error=` / `?reset=1` query values. */
  notice?: LoginNotice;
}

export function LoginForm({ callbackUrl, notice }: LoginFormProps) {
  const t = useTranslations("auth.login");
  const tAll = useTranslations();
  const { fieldError, formError } = useErrorText();
  const router = useRouter();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting, isSubmitSuccessful },
  } = useForm<LoginInput>({ resolver: zodResolver(loginSchema) });

  const onValid = async ({ email, password }: LoginInput) => {
    const result = await signIn("credentials", { email, password, redirect: false });
    if (result.error) {
      // CredentialsSignin carries the API code (INVALID_CREDENTIALS, a
      // customer account signing in here, ACCOUNT_DISABLED, …).
      setError("root", { type: "server", message: result.code ?? "INTERNAL_SERVER_ERROR" });
      return;
    }
    // "/" routes by role: admin → /admin, staff → /staff.
    router.replace(safeCallbackUrl(callbackUrl, "/"));
    router.refresh();
  };

  const rootCode = errors.root?.message;
  return (
    <>
      <AuthHeading title={t("title")} subtitle={t("subtitle")} />

      {rootCode ? (
        <Alert tone="error" data-testid="form-error" data-error-code={rootCode}>
          {formError(rootCode)}
        </Alert>
      ) : notice ? (
        <Alert
          tone={notice.tone}
          data-testid={notice.tone === "success" ? "reset-success" : "form-error"}
        >
          {tAll(notice.key)}
        </Alert>
      ) : null}

      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="login-email"
          field="email"
          type="email"
          autoComplete="username"
          label={t("email")}
          error={fieldError("email", errors.email)}
          {...register("email")}
        />
        <div className="flex flex-col gap-2">
          <TextField
            id="login-password"
            field="password"
            type="password"
            autoComplete="current-password"
            label={t("password")}
            error={fieldError("password", errors.password)}
            {...register("password")}
          />
          <Link href="/forgot-password" className="self-end text-sm">
            {t("forgotPassword")}
          </Link>
        </div>
        <Button
          type="submit"
          size="lg"
          block
          className="mt-1"
          data-testid="login-submit"
          disabled={isSubmitting || isSubmitSuccessful}
        >
          {t("submit")}
        </Button>
      </form>

      <p className="text-caption leading-relaxed text-muted">
        <Phrases text={t("footnote")} />
      </p>
    </>
  );
}
