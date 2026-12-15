"use client";

import { useTranslations } from "next-intl";
import { useCallback } from "react";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";

/** Interpolation params for `fieldErrors.TOO_SHORT` / `TOO_LONG`, per field. */
export type FieldLimits = Partial<Record<string, { min?: number; max?: number }>>;

const NO_LIMITS: FieldLimits = {};

/**
 * Translators for the codes the profile forms keep in react-hook-form errors:
 * field errors hold a field code (from zod or the API), the root error holds
 * an API code. Translating at render keeps the text in the current locale.
 */
export function useErrorText(limits: FieldLimits = NO_LIMITS) {
  const t = useTranslations();
  const fieldError = useCallback(
    (field: string, error: { message?: string } | undefined): string | undefined =>
      error?.message ? t(fieldErrorMessageKey(error.message), limits[field]) : undefined,
    [t, limits],
  );
  const formError = useCallback((code: string): string => t(errorMessageKey(code)), [t]);
  return { fieldError, formError };
}
