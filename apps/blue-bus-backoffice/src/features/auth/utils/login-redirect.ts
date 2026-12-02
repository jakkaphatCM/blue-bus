/**
 * Where the proxy sends a visitor without a usable session. `path` is the
 * requested pathname plus search; it comes back as `?callbackUrl=` so the
 * login form can return there (the form sanitizes it again). "/" is left
 * out because it only routes by role. `sessionExpired` (the refresh was
 * refused) adds `?error=REFRESH_TOKEN_INVALID` for the session-expired notice.
 */
export function loginRedirectPath(path: string, sessionExpired: boolean): string {
  const params = new URLSearchParams();
  if (path !== "/") params.set("callbackUrl", path);
  if (sessionExpired) params.set("error", "REFRESH_TOKEN_INVALID");
  const query = params.toString();
  return query ? `/login?${query}` : "/login";
}
