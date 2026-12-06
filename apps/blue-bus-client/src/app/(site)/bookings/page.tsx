import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { MyBookingsPage } from "@/features/booking";

export async function generateMetadata() {
  const t = await getTranslations("myBookings");
  return { title: t("title") };
}

export async function MyBookingsRoute() {
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent("/bookings")}`);
  }
  return <MyBookingsPage />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default MyBookingsRoute;
