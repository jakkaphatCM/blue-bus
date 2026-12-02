import { redirect } from "next/navigation";
import { type ReactNode } from "react";
import { auth } from "@/auth";
import { AppShell } from "@/components/app-shell";
import { AppNav } from "@/components/nav/app-nav";
import { isSignedIn, LogoutButton } from "@/features/auth";
import { AbilityProvider, defineRulesFor } from "@/lib/casl";
import { getServerAbility } from "@/lib/casl/server";

/**
 * Server guard for /staff (the proxy is only the first layer): anyone who may
 * not read StaffArea goes to "/", which routes them by role.
 */
export async function StaffLayout({ children }: { children: ReactNode }) {
  const ability = await getServerAbility();
  if (ability.cannot("read", "StaffArea")) redirect("/");
  const session = await auth();
  if (!isSignedIn(session)) redirect("/login");
  const { name, role } = session.user;
  return (
    <AbilityProvider rules={defineRulesFor({ role })}>
      <AppShell user={{ name, role }} nav={<AppNav />} logout={<LogoutButton />}>
        {children}
      </AppShell>
    </AbilityProvider>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffLayout;
