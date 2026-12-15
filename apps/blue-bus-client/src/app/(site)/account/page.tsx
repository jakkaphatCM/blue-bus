import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { PageMain } from "@/components/page-main";
import { isSignedIn } from "@/features/auth";
import { ProfilePage } from "@/features/profile";

export async function generateMetadata() {
  const t = await getTranslations("auth.account");
  return { title: t("title") };
}

export async function AccountPage() {
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) redirect(`/login?callbackUrl=${encodeURIComponent("/account")}`);
  return (
    <PageMain data-testid="account-page" className="gap-5">
      <ProfilePage />
    </PageMain>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default AccountPage;
