import type { Locale } from "@/i18n/locales";

/** Form values of the profile card; `phone` is "" when the customer has none. */
export interface ProfileInput {
  name: string;
  phone: string;
  language: Locale;
}

export interface PasswordInput {
  currentPassword: string;
  newPassword: string;
}
