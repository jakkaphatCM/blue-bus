"use client";

import { signOut } from "next-auth/react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { cn } from "@/lib/utils";

/**
 * Signs out and returns to /login. The Auth.js signOut event in src/auth.ts
 * revokes the API session (D24).
 */
export function LogoutButton({ className }: { className?: string }) {
  const t = useTranslations("auth");
  const [pending, setPending] = useState(false);
  return (
    <button
      type="button"
      data-testid="logout-button"
      disabled={pending}
      onClick={() => {
        setPending(true);
        void signOut({ redirectTo: "/login" });
      }}
      className={cn(
        "inline-flex min-h-touch items-center justify-center gap-2 rounded-field border border-navy-foreground/25 px-3.5 text-sm font-medium text-navy-foreground hover:bg-navy-foreground/10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-navy-accent disabled:opacity-60",
        className,
      )}
    >
      <svg
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        <path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3" />
        <path d="M10 17l5-5-5-5M15 12H4" />
      </svg>
      {t("logout")}
    </button>
  );
}
