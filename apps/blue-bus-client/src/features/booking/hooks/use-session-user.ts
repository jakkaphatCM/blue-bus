"use client";

import { useSession } from "next-auth/react";
import { isSignedIn } from "@/lib/session-state";

export interface SessionUser {
  /** The session has loaded (signed in or not). */
  known: boolean;
  signedIn: boolean;
  /** The user's public ID; "" when signed out. */
  userId: string;
  /** The account email, the default contact email; "" when signed out. */
  email: string;
}

export function useSessionUser(): SessionUser {
  const { data, status } = useSession();
  const signedIn = isSignedIn(data);
  return {
    known: status !== "loading",
    signedIn,
    userId: signedIn ? data.user.id : "",
    email: signedIn ? data.user.email : "",
  };
}
