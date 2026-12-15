import { LOCALES, type Locale } from "@/i18n/locales";
import type { AuthUser } from "../types";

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
  return {
    ...user,
    ...(typeof name === "string" && name.trim() !== "" ? { name } : {}),
    ...(isLocale(language) ? { language } : {}),
  };
}
