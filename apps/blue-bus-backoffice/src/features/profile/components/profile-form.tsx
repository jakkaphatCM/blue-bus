"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useSession } from "next-auth/react";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import type { AuthUser } from "@/features/auth/server";
import { useErrorText } from "../hooks/use-error-text";
import { localeCookieString } from "@/i18n/locale-cookie";
import { LOCALES, type Locale } from "@/i18n/locales";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useUpdateProfile } from "../api/profile-api";
import type { ProfileInput } from "../types";
import { NAME_MAX, profileSchema } from "../utils/schemas";

const FIELD_LIMITS = { name: { max: NAME_MAX } };
const FORM_FIELDS = ["name", "phone", "language"] as const;

function isLocale(value: string): value is Locale {
  return (LOCALES as readonly string[]).includes(value);
}

function valuesOf(user: AuthUser, fallback: Locale): ProfileInput {
  return { name: user.name, phone: user.phone ?? "", language: user.language ?? fallback };
}

/** "Personal details" card of the profile page: name, phone and language (email is read-only). */
export function ProfileForm({ user }: { user: AuthUser }) {
  const t = useTranslations("profile.personal");
  const { fieldError, formError } = useErrorText(FIELD_LIMITS);
  const rawLocale = useLocale();
  const activeLocale: Locale = isLocale(rawLocale) ? rawLocale : "th";
  const router = useRouter();
  const { update } = useSession();
  const { mutateAsync } = useUpdateProfile();
  const [saved, setSaved] = useState(false);
  const {
    register,
    handleSubmit,
    reset,
    resetField,
    setError,
    clearErrors,
    formState: { errors, isDirty, isSubmitting, dirtyFields },
  } = useForm<ProfileInput>({
    resolver: zodResolver(profileSchema),
    defaultValues: valuesOf(user, activeLocale),
  });

  // A header switch changes the page language: follow it unless the user is
  // editing the radio (the name and phone they typed stay).
  const languageDirty = Boolean(dirtyFields.language);
  const seenLocale = useRef(activeLocale);
  useEffect(() => {
    if (seenLocale.current === activeLocale) return;
    seenLocale.current = activeLocale;
    if (!languageDirty) resetField("language", { defaultValue: activeLocale });
  }, [activeLocale, languageDirty, resetField]);

  useEffect(() => {
    if (isDirty) setSaved(false);
  }, [isDirty]);

  const onValid = async (values: ProfileInput) => {
    clearErrors("root");
    setSaved(false);
    try {
      const next = await mutateAsync(values);
      const language = next.language ?? values.language;
      reset(valuesOf(next, language));
      setSaved(true);
      if (language !== activeLocale) document.cookie = localeCookieString(language);
      // Best effort: the profile is already saved, so a failed session sync
      // must not read as a failed save.
      try {
        await update({ name: next.name, language });
      } catch (syncError) {
        console.warn("session update failed after profile save", syncError);
      }
      // The shell's header name comes from the server layout's session, which
      // reads the cookie `update()` just rewrote: refresh after it, on every save.
      router.refresh();
    } catch (error) {
      const apiError = parseApiError(error);
      let allShown = apiError.fields.length > 0;
      for (const { field, code } of apiError.fields) {
        const target = FORM_FIELDS.find((name) => name === field);
        if (target) setError(target, { type: "server", message: code });
        else allShown = false;
      }
      if (!allShown) setError("root", { type: "server", message: apiError.code });
    }
  };

  const rootCode = errors.root?.message;
  return (
    <section className="flex flex-col gap-4 rounded-card border border-line bg-surface p-5">
      <h2 className="text-lg font-semibold">{t("title")}</h2>

      {rootCode ? (
        <Alert tone="error" data-testid="form-error" data-error-code={rootCode}>
          {formError(rootCode)}
        </Alert>
      ) : null}

      <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-4">
        <TextField
          id="profile-name"
          field="name"
          type="text"
          autoComplete="name"
          label={t("name")}
          error={fieldError("name", errors.name)}
          {...register("name")}
        />
        <TextField
          id="profile-email"
          field="email"
          type="email"
          autoComplete="email"
          label={t("email")}
          hint={t("emailLocked")}
          value={user.email}
          readOnly
          className="bg-page text-muted"
        />
        <TextField
          id="profile-phone"
          field="phone"
          type="tel"
          autoComplete="tel"
          inputMode="tel"
          label={
            <>
              {t("phone")} <span className="font-normal text-muted">{t("optional")}</span>
            </>
          }
          hint={t("phoneHint")}
          error={fieldError("phone", errors.phone)}
          {...register("phone")}
        />

        <fieldset className="flex flex-col gap-1.5">
          <legend className="mb-1.5 text-sm font-medium">{t("language")}</legend>
          <div className="inline-flex w-fit rounded-field border border-line-strong bg-surface p-0.5">
            {LOCALES.map((code) => (
              <label key={code} className="relative">
                <input
                  type="radio"
                  value={code}
                  data-testid={`profile-language-${code}`}
                  className="peer sr-only"
                  {...register("language")}
                />
                <span
                  className={cn(
                    "inline-flex min-h-touch min-w-24 cursor-pointer items-center justify-center rounded-field px-4 text-sm font-medium text-muted",
                    "peer-checked:bg-brand peer-checked:text-brand-foreground",
                    "peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand",
                  )}
                >
                  {code === "th" ? t("languageTh") : t("languageEn")}
                </span>
              </label>
            ))}
          </div>
        </fieldset>

        <div className="flex items-center justify-end gap-3">
          <span role="status" className="text-sm text-success-foreground">
            {saved && !isDirty ? t("saved") : null}
          </span>
          <Button type="submit" data-testid="profile-save" disabled={!isDirty || isSubmitting}>
            {t("save")}
          </Button>
        </div>
      </form>
    </section>
  );
}
