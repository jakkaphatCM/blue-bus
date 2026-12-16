import { redirect } from "next/navigation";
import { type ReactNode } from "react";
import { AppShell } from "@/components/app-shell";
import { AppNav } from "@/components/nav/app-nav";
import { isBackofficeSession, LogoutButton } from "@/features/auth";
import { LanguageSwitcher } from "@/features/profile";
import { AbilityProvider, defineRulesFor } from "@/lib/casl";
import { getServerAbility } from "@/lib/casl/server";
import { currentSession } from "@/lib/session";

const MENU_LOGOUT = "h-11 w-full justify-start border-0 text-danger hover:bg-danger-subtle";

/**
 * Server guard for /staff (the proxy is only the first layer): anyone who may
 * not read StaffArea goes to "/", which routes them by role. The ability
 * check and this layout share one session read (currentSession).
 */
export async function StaffLayout({ children }: { children: ReactNode }) {
  const ability = await getServerAbility();
  if (ability.cannot("read", "StaffArea")) redirect("/");
  const session = await currentSession();
  if (!isBackofficeSession(session)) redirect("/login");
  const { name, email, role } = session.user;
  return (
    <AbilityProvider rules={defineRulesFor({ role })}>
      <AppShell
        user={{ name, email, role }}
        nav={<AppNav />}
        language={<LanguageSwitcher />}
        logout={<LogoutButton />}
        menuLogout={<LogoutButton className={MENU_LOGOUT} role="menuitem" />}
      >
        {children}
      </AppShell>
    </AbilityProvider>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffLayout;
