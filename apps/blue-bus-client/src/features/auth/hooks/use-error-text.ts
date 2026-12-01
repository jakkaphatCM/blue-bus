"use client";

import { useTranslations } from "next-intl";
import { useCallback } from "react";
import { errorMessageKey, fieldErrorMessageKey } from "../utils/error-messages";
import { FIELD_LIMITS } from "../utils/schemas";

/**
 * Translators for the codes the forms keep in react-hook-form errors: field
 * errors hold a field code (from zod or the API), the root error holds an API
 * code. Translating at render keeps the text in the current locale.
 */
export function useErrorText() {
  const t = useTranslations();
  const fieldError = useCallback(
    (field: string, error: { message?: string } | undefined): string | undefined =>
      error?.message ? t(fieldErrorMessageKey(error.message), FIELD_LIMITS[field]) : undefined,
    [t],
  );
  const formError = useCallback((code: string): string => t(errorMessageKey(code)), [t]);
  return { fieldError, formError };
}
