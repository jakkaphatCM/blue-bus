import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { PayPage } from "@/features/booking";

interface PayRouteProps {
  params: Promise<{ bookingId: string }>;
}

export async function generateMetadata() {
  const t = await getTranslations("payment");
  return { title: t("title") };
}

export async function PayRoute({ params }: PayRouteProps) {
  const { bookingId } = await params;
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent(`/bookings/${bookingId}/pay`)}`);
  }
  // Keyed so another booking starts from a fresh query, form and key.
  return <PayPage key={bookingId} bookingId={bookingId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default PayRoute;
