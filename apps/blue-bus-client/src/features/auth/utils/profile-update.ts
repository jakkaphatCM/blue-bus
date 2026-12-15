import { LOCALES, type Locale } from "@/i18n/locales";
import type { AuthUser } from "../types";

/** Same cap as the API (code points). */
const MAX_NAME_LENGTH = 100;

function isLocale(value: unknown): value is Locale {
  return typeof value === "string" && (LOCALES as readonly string[]).includes(value);
}

/**
 * Applies the client's `update()` payload to the JWT's copy of the user.
 * Only `name` (non-empty string) and `language` (a supported locale) are
 * taken: the payload comes from the browser, so it can never change the
 * id, email, role or phone.
 */
export function applyProfileUpdate(user: AuthUser, patch: unknown): AuthUser {
  if (typeof patch !== "object" || patch === null) return user;
  const { name, language } = patch as Record<string, unknown>;
  const trimmed = typeof name === "string" ? name.trim() : "";
  const nameOk = trimmed !== "" && Array.from(trimmed).length <= MAX_NAME_LENGTH;
  return {
    ...user,
    ...(nameOk ? { name: trimmed } : {}),
    ...(isLocale(language) ? { language } : {}),
  };
}
