import type { Locale } from "@/i18n/locales";

/** The signed-in user as the API returns it (`user` in AuthSessionResponse). */
export interface AuthUser {
  id: string;
  name: string;
  email: string;
  role: "customer";
  hasPassword: boolean;
  phone: string | null;
  language: Locale | null;
}

/**
 * The API's `auth.session` item: what login, register, Google and refresh
 * return. Timestamps are RFC 3339 strings.
 */
export interface BackendSession {
  accessToken: string;
  accessTokenExpiresAt: string;
  refreshToken: string;
  refreshTokenExpiresAt: string;
  user: AuthUser;
}

/** Fields the Auth.js JWT carries for the backend session. */
export interface SessionJwtFields {
  accessToken: string;
  accessTokenExpiresAt: string;
  refreshToken: string;
  refreshTokenExpiresAt: string;
  user: AuthUser;
  error: undefined;
  refreshPending: undefined;
}
