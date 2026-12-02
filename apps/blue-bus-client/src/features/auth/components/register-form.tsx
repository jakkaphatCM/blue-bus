"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { signIn } from "next-auth/react";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useErrorText } from "@/hooks/use-error-text";
import { safeCallbackUrl, withCallbackUrl } from "../utils/callback-url";
import { FIELD_LIMITS, registerSchema, type RegisterInput } from "../utils/schemas";
import { AuthHeading } from "./auth-heading";
import { GoogleButton } from "./google-button";
import { OrDivider } from "./or-divider";

export interface RegisterFormProps {
  /** Raw `?callbackUrl=`; sanitized before any redirect. */
  callbackUrl?: string;
}

const ALERT_LINK = "text-danger-foreground underline hover:text-danger-foreground";

export function RegisterForm({ callbackUrl }: RegisterFormProps) {
  const t = useTranslations("auth.register");
  const { fieldError, formError } = useErrorText(FIELD_LIMITS);
  const router = useRouter();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting, isSubmitSuccessful },
  } = useForm<RegisterInput>({ resolver: zodResolver(registerSchema) });

  const onValid = async ({ name, email, password }: RegisterInput) => {
    const result = await signIn("credentials", {
      mode: "register",
      name,
      email,
      password,
      redirect: false,
    });
    if (result.error) {
      setError("root", { type: "server", message: result.code ?? "INTERNAL_SERVER_ERROR" });
      return;
    }
    // D18: registering signs the user in; continue where they were going.
    router.replace(safeCallbackUrl(callbackUrl, "/"));
    router.refresh();
  };

  const loginHref = withCallbackUrl("/login", callbackUrl);
  const rootCode = errors.root?.message;
  return (
    <>
      <AuthHeading title={t("title")} subtitle={t("subtitle")} />

      {rootCode ? (
        <Alert tone="error" data-testid="form-error" data-error-code={rootCode}>
          {formError(rootCode)}
          {rootCode === "EMAIL_TAKEN" ? (
            <>
              {" "}
              {t.rich("emailTakenActions", {
                login: (chunks) => (
                  <Link href={loginHref} className={ALERT_LINK}>
                    {chunks}
                  </Link>
                ),
                reset: (chunks) => (
                  <Link href="/forgot-password" className={ALERT_LINK}>
                    {chunks}
                  </Link>
                ),
              })}
            </>
          ) : null}
        </Alert>
      ) : null}

      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="register-name"
          field="name"
          type="text"
          autoComplete="name"
          label={t("name")}
          error={fieldError("name", errors.name)}
          {...register("name")}
        />
        <TextField
          id="register-email"
          field="email"
          type="email"
          autoComplete="email"
          label={t("email")}
          error={fieldError("email", errors.email)}
          {...register("email")}
        />
        <TextField
          id="register-password"
          field="password"
          type="password"
          autoComplete="new-password"
          label={t("password")}
          hint={t("passwordHint")}
          error={fieldError("password", errors.password)}
          {...register("password")}
        />
        <Button
          type="submit"
          size="lg"
          block
          className="mt-1"
          data-testid="register-submit"
          disabled={isSubmitting || isSubmitSuccessful}
        >
          {t("submit")}
        </Button>
      </form>

      <OrDivider />
      <GoogleButton mode="signUp" callbackUrl={callbackUrl} />

      <p className="mt-auto text-center text-sm text-muted lg:mt-0">
        {t("haveAccount")} <Link href={loginHref}>{t("loginLink")}</Link>
      </p>
    </>
  );
}
