import NextAuth, { CredentialsSignin } from "next-auth";
import Credentials from "next-auth/providers/credentials";
import {
  applyProfileUpdate,
  createKeyedSingleFlight,
  isTransientRefreshError,
  loginRequest,
  logoutRequest,
  nextToken,
  refreshRequest,
  type BackendSession,
  type SingleFlightEntry,
} from "@/features/auth/server";
import { LOCALE_COOKIE_OPTIONS } from "@/i18n/locale-cookie";
import { LOCALE_COOKIE } from "@/i18n/locales";
import { parseApiError } from "@/lib/api-error";

/**
 * A failed credentials sign-in. `code` is the API error code (e.g.
 * INVALID_CREDENTIALS, ACCOUNT_DISABLED); Auth.js hands it to
 * `signIn("credentials", { redirect: false })` as `result.code`.
 */
class ApiSignInError extends CredentialsSignin {
  constructor(code: string) {
    super();
    this.code = code;
  }
}

/**
 * Refresh single-flight (Review Focus 2). Auth.js can run the jwt callback
 * concurrently for one session (parallel requests carrying the same cookie).
 * The API rotates the refresh token, so a second refresh with the same token
 * gets REFRESH_TOKEN_INVALID; marking that session RefreshFailed would sign
 * the user out although the first refresh succeeded. Concurrent callbacks in
 * this process therefore share one in-flight refresh per refresh token, and
 * a duplicate arriving up to 10 s later (e.g. a request that left before the
 * rotated cookie came back) reuses the result.
 *
 * The map hangs off globalThis so every copy of this module in the process
 * (Next can bundle it into more than one server layer) shares it.
 *
 * A transient failure (5xx, 408, 429, no response) is reused for
 * REFRESH_FAILURE_REUSE_MS too. The proxy refreshes first and can write the
 * rotated cookie; a server component running auth() in the same request
 * cannot. Without the reuse it would retry, rotate the refresh token if the
 * API had just recovered, lose the new cookie, and the next request would
 * present a rotated-out token and sign the user out.
 *
 * LIMITATION: this only covers one server process. With several instances,
 * two requests of one session routed to different instances can still race,
 * and the loser ends up RefreshFailed (the user signs in again). Fixing that
 * needs a shared store (e.g. Redis), or the API accepting the previous token
 * for a while; it does not. The API only refuses it for RefreshReuseGrace
 * (1 min) after the rotation and revokes the session when it is presented
 * later (refresh-token reuse detection, feature 27).
 */
const REFRESH_REUSE_MS = 10_000;
const REFRESH_FAILURE_REUSE_MS = 5_000;
const refreshStoreKey = Symbol.for("blue-bus-backoffice.auth.refresh-single-flight");
const globalStore = globalThis as typeof globalThis & {
  [refreshStoreKey]?: Map<string, SingleFlightEntry<BackendSession>>;
};
const refreshOnce = createKeyedSingleFlight(refreshRequest, {
  ttlMs: REFRESH_REUSE_MS,
  store: (globalStore[refreshStoreKey] ??= new Map()),
  cacheRejection: isTransientRefreshError,
  rejectionTtlMs: REFRESH_FAILURE_REUSE_MS,
});

function asString(value: unknown): string {
  return typeof value === "string" ? value : "";
}

/**
 * Own session cookie name. The client app also runs on localhost with the
 * default `authjs.session-token`, and cookies ignore ports, so a shared name
 * would make each app read (and overwrite) the other's session. Options mirror
 * Auth.js defaultCookies (httpOnly, lax, path /, secure with the __Secure-
 * prefix over https). The name doubles as the JWE salt, so proxy, auth() and
 * the route handler all see this one config.
 */
const SESSION_COOKIE = "bluebus-bo.session-token";
const useSecureCookies = process.env.AUTH_URL
  ? process.env.AUTH_URL.startsWith("https:")
  : process.env.NODE_ENV === "production";

/**
 * Auth.js (next-auth v5) instance. The JWT cookie owns the backend session
 * (access + refresh token); the jwt callback is the single place that stores
 * and refreshes it.
 */
export const { handlers, auth, signIn, signOut } = NextAuth({
  useSecureCookies,
  cookies: {
    sessionToken: {
      name: `${useSecureCookies ? "__Secure-" : ""}${SESSION_COOKIE}`,
      options: { httpOnly: true, sameSite: "lax", path: "/", secure: useSecureCookies },
    },
  },
  // Cookie lifetime. Auth.js slides it on every request, so it is no hard cap;
  // the real limit is the API session's absolute 30 days (D12), after which
  // the refresh is refused and the session ends.
  session: { strategy: "jwt", maxAge: 30 * 24 * 60 * 60 },
  // Every Auth.js error lands on /login?error=<type>.
  pages: { signIn: "/login", error: "/login" },
  providers: [
    Credentials({
      credentials: {
        email: { label: "Email" },
        password: { label: "Password", type: "password" },
      },
      async authorize(credentials) {
        const email = asString(credentials.email);
        const password = asString(credentials.password);
        let backendSession: BackendSession;
        try {
          backendSession = await loginRequest(email, password);
        } catch (error) {
          throw new ApiSignInError(parseApiError(error).code);
        }
        const { user } = backendSession;
        return { id: user.id, name: user.name, email: user.email, backendSession };
      },
    }),
  ],
  callbacks: {
    jwt({ token, user, trigger, session }) {
      // Profile saved in the browser: mirror name and language into the JWT
      // copy of the user, no refresh round trip.
      if (trigger === "update" && token.user) {
        return { ...token, user: applyProfileUpdate(token.user, session) };
      }
      // `user` is only present on the sign-in call; next-auth's
      // types declare `user` non-optional (known quirk), so widen it first.
      const signInUser = user as typeof user | undefined;
      // Only a refused refresh (4xx) ends the session; on a 5xx or network
      // error the token is kept and the next request tries again.
      return nextToken(token, {
        signInSession: signInUser?.backendSession,
        now: new Date(),
        refresh: refreshOnce,
      });
    },
    session({ session, token }) {
      session.accessToken = token.accessToken;
      session.error = token.error;
      session.refreshPending = token.refreshPending;
      if (token.user) {
        const { id, name, email, role, language } = token.user;
        session.user = { ...session.user, id, name, email, role, language };
      }
      return session;
    },
  },
  events: {
    // The account's saved language wins over the cookie on a new sign-in.
    // Runs inside the route handler / server action, where cookies() is
    // writable.
    async signIn({ user }) {
      const signInUser = user as typeof user | undefined;
      const language = signInUser?.backendSession?.user.language;
      if (!language) return;
      try {
        // Imported here: auth.ts also lands in the client graph through the
        // lazy `import("@/auth")` in service/api.ts, and a top-level
        // `next/headers` import fails that graph's build.
        const { cookies } = await import("next/headers");
        (await cookies()).set(LOCALE_COOKIE, language, LOCALE_COOKIE_OPTIONS);
      } catch (error) {
        // A locale cookie must never fail a sign-in.
        console.warn("could not set the locale cookie on sign-in", error);
      }
    },
    // D24: revoke the current API session. Best effort: the cookie is cleared
    // either way, and an expired access token just gets a 401 here.
    async signOut(message) {
      const accessToken = "token" in message ? message.token?.accessToken : undefined;
      if (!accessToken) return;
      try {
        await logoutRequest(accessToken);
      } catch {
        // ignored
      }
    },
  },
});
