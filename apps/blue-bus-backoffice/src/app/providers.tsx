"use client";

import { useState, type ReactNode } from "react";
import { QueryClientProvider } from "@tanstack/react-query";
import type { Session } from "next-auth";
import { SessionProvider, useSession } from "next-auth/react";
import { isBackofficeSession } from "@/features/auth";
import { setAccessToken } from "@/service/token-store";
import { makeQueryClient } from "@/lib/query-client";

/**
 * Mirrors the session's access token into the module-scoped store during
 * render — before any descendant data hooks mount — so the axios request
 * interceptor reads it synchronously (see src/service/api.ts). A session
 * whose refresh failed counts as signed out, so no stale token is pushed.
 */
function AccessTokenSync() {
  const { data } = useSession();
  setAccessToken(isBackofficeSession(data) ? data.accessToken : undefined);
  return null;
}

export interface ProvidersProps {
  children: ReactNode;
  /**
   * The request's session from `auth()` in the root layout. Without it
   * `useSession()` starts out loading on a full page load, so the first
   * queries went out with no token, got 401 and recovered only through the
   * refresh-retry path.
   */
  session: Session | null;
}

export function Providers({ children, session }: ProvidersProps) {
  const [queryClient] = useState(() => makeQueryClient());
  return (
    <SessionProvider session={session}>
      <AccessTokenSync />
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </SessionProvider>
  );
}
