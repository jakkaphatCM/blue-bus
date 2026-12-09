import { NextResponse } from "next/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth/server";

const PROTECTED_PREFIXES = ["/account", "/hold", "/booking", "/bookings", "/orders"];
const GUEST_ONLY_PATHS = ["/login", "/register"];

function isProtected(pathname: string): boolean {
  return PROTECTED_PREFIXES.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

/**
 * Route guard (D14, first layer; pages check again on the server).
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

  if (!signedIn && isProtected(pathname)) {
    const url = new URL("/login", req.nextUrl.origin);
    url.searchParams.set("callbackUrl", `${pathname}${search}`);
    return NextResponse.redirect(url);
  }
  if (signedIn && GUEST_ONLY_PATHS.includes(pathname)) {
    return NextResponse.redirect(new URL("/", req.nextUrl.origin));
  }
  return NextResponse.next();
});

export const config = {
  // Every page route: skip Next internals, the Auth.js endpoints (they manage
  // their own cookies) and files with an extension (static assets).
  matcher: ["/((?!_next/|api/auth|.*\\.[\\w]+$).*)"],
};
