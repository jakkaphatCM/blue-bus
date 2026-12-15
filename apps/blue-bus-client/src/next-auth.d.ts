import type { AuthUser, BackendSession } from "@/features/auth/server";

// Session/JWT augmentation for the backend session (see src/auth.ts). The
// refresh token stays in the encrypted JWT cookie and is never put on the
// Session, which reaches the browser.
declare module "next-auth" {
  interface Session {
    accessToken?: string;
    error?: "RefreshFailed";
    /**
     * The access token has expired and its refresh failed transiently: a 401
     * now means "API unreachable", not "signed out" (see nextToken).
     */
    refreshPending?: true;
    user: Pick<AuthUser, "id" | "name" | "email" | "role" | "language">;
  }

  interface User {
    /** Set by the credentials authorize() for the jwt callback to copy. */
    backendSession?: BackendSession;
  }

  interface Account {
    /** Set by the signIn callback after the Google exchange. */
    backendSession?: BackendSession;
  }
}

declare module "next-auth/jwt" {
  interface JWT {
    accessToken?: string;
    accessTokenExpiresAt?: string;
    refreshToken?: string;
    refreshTokenExpiresAt?: string;
    user?: AuthUser;
    error?: "RefreshFailed";
    refreshPending?: true;
  }
}
