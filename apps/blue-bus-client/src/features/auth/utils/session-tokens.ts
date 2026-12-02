import type { BackendSession, SessionJwtFields } from "../types";

/** Refresh when fewer than this many milliseconds of access token remain. */
const REFRESH_LEEWAY_MS = 60_000;

/**
 * True when the access token has fewer than 60 s left, has expired, or its
 * expiry cannot be parsed (a token we cannot date is treated as stale).
 */
export function needsRefresh(accessTokenExpiresAt: string, now: Date): boolean {
  const remainingMs = Date.parse(accessTokenExpiresAt) - now.getTime();
  return !(remainingMs >= REFRESH_LEEWAY_MS);
}

/** Maps a backend session onto the Auth.js JWT, clearing a previous error. */
export function toJwtFields(s: BackendSession): SessionJwtFields {
  return {
    accessToken: s.accessToken,
    accessTokenExpiresAt: s.accessTokenExpiresAt,
    refreshToken: s.refreshToken,
    refreshTokenExpiresAt: s.refreshTokenExpiresAt,
    user: s.user,
    error: undefined,
  };
}
