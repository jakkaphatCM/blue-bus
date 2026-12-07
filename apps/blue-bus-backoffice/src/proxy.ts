import { NextResponse } from "next/server";
import { auth } from "@/auth";
import { proxyDecision } from "@/features/auth/server";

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
  const decision = proxyDecision(pathname, search, req.auth);
  if (decision.action === "redirect") {
    return NextResponse.redirect(new URL(decision.to, req.nextUrl.origin));
  }
  return NextResponse.next();
});

export const config = {
  // Every page route: skip Next internals, the Auth.js endpoints (they manage
  // their own cookies), /api/v1 (the dev rewrite to the Go API runs after the
  // proxy, so a signed-out call would otherwise be redirected to /login) and
  // files with an extension (static assets, icons, /brand/*.svg). A literal on
  // purpose: Next reads it statically; api-base.test.ts reads this line.
  matcher: ["/((?!_next/|api/auth|api/v1/|.*\\.[\\w]+$).*)"],
};
