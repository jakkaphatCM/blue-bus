"use client";

import { useState, type ReactNode } from "react";
import { QueryClientProvider } from "@tanstack/react-query";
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

export function Providers({ children }: { children: ReactNode }) {
  const [queryClient] = useState(() => makeQueryClient());
  return (
    <SessionProvider>
      <AccessTokenSync />
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </SessionProvider>
  );
}
