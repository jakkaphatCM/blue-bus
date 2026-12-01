import type { JWT } from "next-auth/jwt";
import { isAxiosError } from "@/service/api";
import type { BackendSession } from "../types";
import { needsRefresh, toJwtFields } from "./session-tokens";

/**
 * True when a failed refresh means the backend session is gone: the API
 * answered with a 4xx (401 REFRESH_TOKEN_INVALID, 403 …). A 5xx, 408, 429 or
 * no response at all (status 0) is transient: the token is kept and the next
 * request tries the refresh again, so an API blip never signs the user out.
 */
export function shouldEndSession(status: number): boolean {
  return status >= 400 && status < 500 && status !== 408 && status !== 429;
}

/** HTTP status of a failed API call; 0 when there was no response. */
function responseStatus(error: unknown): number {
  return isAxiosError(error) ? (error.response?.status ?? 0) : 0;
}

/** Keeps the user, drops every backend token and flags the session. */
function refreshFailed(token: JWT): JWT {
  return {
    ...token,
    accessToken: undefined,
    accessTokenExpiresAt: undefined,
    refreshToken: undefined,
    refreshTokenExpiresAt: undefined,
    error: "RefreshFailed",
  };
}

export interface NextTokenInput {
  /** The backend session of a sign-in call (credentials or Google). */
  signInSession?: BackendSession | undefined;
  now: Date;
  /** Exchanges a refresh token for a new backend session; throws on failure. */
  refresh: (refreshToken: string) => Promise<BackendSession>;
}

/**
 * The Auth.js jwt callback's decision, without Auth.js: on sign-in store the
 * backend session; otherwise refresh when the access token is about to
 * expire. A refused refresh (see shouldEndSession) ends the session; a
 * transient failure keeps the token unchanged.
 */
export async function nextToken(
  token: JWT,
  { signInSession, now, refresh }: NextTokenInput,
): Promise<JWT> {
  if (signInSession) {
    return { ...token, sub: signInSession.user.id, ...toJwtFields(signInSession) };
  }
  if (!token.refreshToken || !token.accessTokenExpiresAt) return token;
  if (!needsRefresh(token.accessTokenExpiresAt, now)) return token;
  try {
    return { ...token, ...toJwtFields(await refresh(token.refreshToken)) };
  } catch (error) {
    return shouldEndSession(responseStatus(error)) ? refreshFailed(token) : token;
  }
}
