import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { CheckoutPage } from "@/features/booking";

export async function generateMetadata() {
  const t = await getTranslations("booking");
  return { title: t("title") };
}

export async function BookingRoute() {
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) redirect(`/login?callbackUrl=${encodeURIComponent("/booking")}`);
  return <CheckoutPage />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BookingRoute;
