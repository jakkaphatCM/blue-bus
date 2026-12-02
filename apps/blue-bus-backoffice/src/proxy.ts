import { NextResponse } from "next/server";
import { auth } from "@/auth";
import { isSignedIn, loginRedirectPath } from "@/features/auth/server";

const PUBLIC_PATHS = ["/login", "/forgot-password", "/reset-password"];
const GUEST_ONLY_PATHS = ["/login"];

/**
 * Route guard (first layer; the /admin and /staff layouts check the role
 * again on the server). Every page except the public auth pages needs a
 * session; a visitor without one goes to /login?callbackUrl=<path>.
 *
 * It also runs `auth()` for every page request on purpose: when the access
 * token is about to expire, the Auth.js jwt callback refreshes it here, and
 * Auth.js writes the rotated session cookie onto this response. A refresh
 * that first happens inside a server component render cannot set cookies,
 * so the browser would keep the old refresh token. The render that follows
 * in the same request still sees the old cookie and runs the jwt callback
 * again; the refresh single-flight in src/auth.ts hands it the same result
 * instead of rotating twice.
 */
export const proxy = auth((req) => {
  const { pathname, search } = req.nextUrl;
  const signedIn = isSignedIn(req.auth);

  if (!signedIn && !PUBLIC_PATHS.includes(pathname)) {
    // A session whose refresh was refused still has its cookie: tell the
    // visitor it expired instead of showing a bare sign-in form.
    const expired = req.auth?.error === "RefreshFailed";
    const target = loginRedirectPath(`${pathname}${search}`, expired);
    return NextResponse.redirect(new URL(target, req.nextUrl.origin));
  }
  if (signedIn && GUEST_ONLY_PATHS.includes(pathname)) {
    return NextResponse.redirect(new URL("/", req.nextUrl.origin));
  }
  return NextResponse.next();
});

export const config = {
  // Every page route: skip Next internals, the Auth.js endpoints (they manage
  // their own cookies) and files with an extension (static assets, icons,
  // /brand/*.svg).
  matcher: ["/((?!_next/|api/auth|.*\\.[\\w]+$).*)"],
};
