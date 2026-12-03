"use client";

import { useSession } from "next-auth/react";
import { isSignedIn } from "@/lib/session-state";

/** Whether the session is known yet and whether it is usable. */
export function useSignedIn(): { known: boolean; signedIn: boolean } {
  const { data, status } = useSession();
  return { known: status !== "loading", signedIn: isSignedIn(data) };
}
