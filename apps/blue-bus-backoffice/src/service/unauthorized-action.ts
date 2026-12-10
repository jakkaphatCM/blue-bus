export interface UnauthorizedInput {
  /** The request already went out once more with a refreshed token. */
  retried: boolean;
  /** The access token of the session read after the 401. */
  token: string | undefined;
  /**
   * The server kept an expired token because its refresh failed transiently
   * (`session.refreshPending`): the API was unreachable, not the session dead.
   */
  pending: boolean;
}

/**
 * What the axios 401 handler does, first match wins: a 401 on the retry
 * means the session is dead (revoked elsewhere), so sign out; a pending
 * refresh fails this request only (the next request refreshes again); a
 * session with no token signs out; otherwise retry once with the new token.
 */
export function unauthorizedAction({
  retried,
  token,
  pending,
}: UnauthorizedInput): "retry" | "signOut" | "fail" {
  if (retried) return "signOut";
  if (pending) return "fail";
  if (!token) return "signOut";
  return "retry";
}
