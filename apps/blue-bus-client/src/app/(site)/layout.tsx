import { type ReactNode } from "react";
import { SiteHeader } from "@/components/site-header";
import { UserMenu } from "@/features/auth";

/** Everything outside the auth pages: the site header over the page. */
export function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <SiteHeader actions={<UserMenu />} />
      {children}
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default SiteLayout;
