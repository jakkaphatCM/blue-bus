import type { Session } from "next-auth";

/**
 * True for a usable session. A session whose refresh failed still carries
 * `user` (so the UI can greet the user) but has no access token, so it
 * counts as signed out everywhere: proxy, server guards, UserMenu and the
 * client token store.
 */
export function isSignedIn(session: Session | null | undefined): session is Session {
  return session?.user !== undefined && session.error === undefined;
}

/**
 * True for a session that may use the backoffice: usable (see isSignedIn) AND
 * an admin or staff role. The role is checked at runtime on purpose: the type
 * says admin | staff, but a cookie decoded from another app's login (same
 * secret) can carry "customer". Such a session counts as signed out here.
 */
export function isBackofficeSession(session: Session | null | undefined): session is Session {
  if (!isSignedIn(session)) return false;
  const role: string = session.user.role;
  return role === "admin" || role === "staff";
}

/** Home path of a backoffice role; anything else belongs on /login. */
export function homePathFor(session: Session | null | undefined): "/admin" | "/staff" | "/login" {
  if (!isBackofficeSession(session)) return "/login";
  return session.user.role === "admin" ? "/admin" : "/staff";
}
