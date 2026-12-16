import { type ReactNode } from "react";
import { SiteHeader } from "@/components/site-header";
import { UserMenu } from "@/features/auth";
import { LanguageSwitcher } from "@/features/profile";

/** Everything outside the auth pages: the site header over the page. */
export function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <SiteHeader
        actions={
          <div className="flex items-center gap-1">
            <LanguageSwitcher />
            <UserMenu />
          </div>
        }
      />
      {children}
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default SiteLayout;
