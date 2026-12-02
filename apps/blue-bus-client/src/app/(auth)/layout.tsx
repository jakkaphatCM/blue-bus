import { type ReactNode } from "react";
import { AuthShell } from "@/features/auth";

/** /login, /register, /forgot-password, /reset-password (URLs unchanged). */
export function AuthLayout({ children }: { children: ReactNode }) {
  return <AuthShell>{children}</AuthShell>;
}

// Next.js requires route files as default exports (eslint carve-out).
export default AuthLayout;
