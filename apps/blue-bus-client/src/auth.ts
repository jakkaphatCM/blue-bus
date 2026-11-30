import NextAuth from "next-auth";
import Credentials from "next-auth/providers/credentials";

/**
 * Auth.js (next-auth v5) instance — the Next.js auth model per
 * fetching-decision.md: the session owns the backend access token; the jwt
 * callback is the single place that stores (and later refreshes) it.
 */
export const { handlers, auth, signIn, signOut } = NextAuth({
  session: { strategy: "jwt" },
  providers: [
    Credentials({
      credentials: {
        email: { label: "Email" },
        password: { label: "Password", type: "password" },
      },
      authorize() {
        // SEAM: call the real login endpoint here and return the user with its
        // backend access token, e.g.
        //   const res = await api.post("/auth/login", credentials)
        //   return { id: res.data.id, email: res.data.email, accessToken: res.data.accessToken }
        // Returning null rejects the sign-in.
        return null;
      },
    }),
  ],
  callbacks: {
    jwt({ token, user }) {
      // `user` is only present on the sign-in call; next-auth's types declare
      // it non-optional (known quirk), so widen before the runtime check.
      const signInUser = user as typeof user | undefined;
      if (signInUser?.accessToken) {
        token.accessToken = signInUser.accessToken;
      }
      // SEAM: token refresh lives here — when the access token nears expiry,
      // exchange the refresh token and update token.accessToken.
      return token;
    },
    session({ session, token }) {
      // Runtime guard instead of relying on the next-auth/jwt augmentation,
      // which some TS setups fail to apply to the JWT index signature.
      session.accessToken = typeof token.accessToken === "string" ? token.accessToken : undefined;
      return session;
    },
  },
});
