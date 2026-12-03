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
