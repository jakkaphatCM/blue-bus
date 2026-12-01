import NextAuth, { CredentialsSignin } from "next-auth";
import Credentials from "next-auth/providers/credentials";
import Google from "next-auth/providers/google";
import type { JWT } from "next-auth/jwt";
import {
  createKeyedSingleFlight,
  googleRequest,
  loginRequest,
  logoutRequest,
  needsRefresh,
  refreshRequest,
  registerRequest,
  toJwtFields,
  type BackendSession,
  type SingleFlightEntry,
} from "@/features/auth/server";
import { parseApiError } from "@/lib/api-error";

/**
 * A failed credentials sign-in. `code` is the API error code (e.g.
 * EMAIL_TAKEN, INVALID_CREDENTIALS, ACCOUNT_DISABLED); Auth.js hands it to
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
 * LIMITATION: this only covers one server process. With several instances,
 * two requests of one session routed to different instances can still race,
 * and the loser ends up RefreshFailed (the user signs in again). Fixing that
 * needs a shared store (e.g. Redis) or a grace window for the previous
 * refresh token in the API (D19 chose neither).
 */
const REFRESH_REUSE_MS = 10_000;
const refreshStoreKey = Symbol.for("blue-bus.auth.refresh-single-flight");
const globalStore = globalThis as typeof globalThis & {
  [refreshStoreKey]?: Map<string, SingleFlightEntry<BackendSession>>;
};
const refreshOnce = createKeyedSingleFlight(refreshRequest, {
  ttlMs: REFRESH_REUSE_MS,
  store: (globalStore[refreshStoreKey] ??= new Map()),
});

function asString(value: unknown): string {
  return typeof value === "string" ? value : "";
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

/**
 * Auth.js (next-auth v5) instance. The JWT cookie owns the backend session
 * (access + refresh token); the jwt callback is the single place that stores
 * and refreshes it.
 */
export const { handlers, auth, signIn, signOut } = NextAuth({
  // Absolute 30-day ceiling (D12); the API's own session expiry still applies.
  session: { strategy: "jwt", maxAge: 30 * 24 * 60 * 60 },
  // Every Auth.js error lands on /login?error=<type>. Denied Google consent
  // arrives as OAuthCallbackError (kind "signIn"); a refusing signIn callback
  // as AccessDenied. Our own Google refusals redirect with the API code.
  pages: { signIn: "/login", error: "/login" },
  providers: [
    Credentials({
      credentials: {
        email: { label: "Email" },
        password: { label: "Password", type: "password" },
        name: { label: "Name" },
        mode: { label: "Mode" },
      },
      async authorize(credentials) {
        const email = asString(credentials.email);
        const password = asString(credentials.password);
        let backendSession: BackendSession;
        try {
          backendSession =
            credentials.mode === "register"
              ? await registerRequest(asString(credentials.name), email, password)
              : await loginRequest(email, password);
        } catch (error) {
          throw new ApiSignInError(parseApiError(error).code);
        }
        const { user } = backendSession;
        return { id: user.id, name: user.name, email: user.email, backendSession };
      },
    }),
    // Reads AUTH_GOOGLE_ID and AUTH_GOOGLE_SECRET.
    Google,
  ],
  callbacks: {
    // Google: exchange the ID token here, so a refusal never creates an
    // Auth.js session. Denied consent never reaches this callback (see pages).
    async signIn({ account }) {
      if (account?.provider !== "google") return true;
      if (!account.id_token) return "/login?error=GOOGLE_TOKEN_INVALID";
      try {
        account.backendSession = await googleRequest(account.id_token);
        return true;
      } catch (error) {
        return `/login?error=${encodeURIComponent(parseApiError(error).code)}`;
      }
    },
    async jwt({ token, user, account }) {
      // `user` and `account` are only present on the sign-in call; next-auth's
      // types declare `user` non-optional (known quirk), so widen it first.
      const signInUser = user as typeof user | undefined;
      const signInSession = signInUser?.backendSession ?? account?.backendSession;
      if (signInSession) {
        return { ...token, sub: signInSession.user.id, ...toJwtFields(signInSession) };
      }

      if (!token.refreshToken || !token.accessTokenExpiresAt) return token;
      if (!needsRefresh(token.accessTokenExpiresAt, new Date())) return token;
      try {
        return { ...token, ...toJwtFields(await refreshOnce(token.refreshToken)) };
      } catch {
        return refreshFailed(token);
      }
    },
    session({ session, token }) {
      session.accessToken = token.accessToken;
      session.error = token.error;
      if (token.user) {
        const { id, name, email, role } = token.user;
        session.user = { ...session.user, id, name, email, role };
      }
      return session;
    },
  },
  events: {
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
