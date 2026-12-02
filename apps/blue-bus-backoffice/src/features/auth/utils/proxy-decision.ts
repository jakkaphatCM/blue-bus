import type { Session } from "next-auth";
import { loginRedirectPath } from "./login-redirect";
import { isBackofficeSession } from "./session-state";

const PUBLIC_PATHS = ["/login", "/forgot-password", "/reset-password"];
const GUEST_ONLY_PATHS = ["/login"];

export type ProxyDecision = { action: "next" } | { action: "redirect"; to: string };

/**
 * The proxy's routing decision, pure. A session of another app's role
 * (e.g. a customer cookie) counts as signed out, so /login renders and a
 * backoffice sign-in replaces it instead of bouncing between / and /staff.
 */
export function proxyDecision(
  pathname: string,
  search: string,
  session: Session | null | undefined,
): ProxyDecision {
  const signedIn = isBackofficeSession(session);
  const refreshFailed = session?.error === "RefreshFailed";
  if (!signedIn && !PUBLIC_PATHS.includes(pathname)) {
    // A session whose refresh was refused still has its cookie: tell the
    // visitor it expired instead of showing a bare sign-in form.
    return { action: "redirect", to: loginRedirectPath(`${pathname}${search}`, refreshFailed) };
  }
  if (signedIn && GUEST_ONLY_PATHS.includes(pathname)) {
    return { action: "redirect", to: "/" };
  }
  return { action: "next" };
}
