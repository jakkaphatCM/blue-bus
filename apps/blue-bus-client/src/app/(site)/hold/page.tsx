import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { HoldPage } from "@/features/seat-hold";

export async function generateMetadata() {
  const t = await getTranslations("hold");
  return { title: t("title") };
}

export async function HoldRoute() {
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) redirect(`/login?callbackUrl=${encodeURIComponent("/hold")}`);
  return <HoldPage />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default HoldRoute;
