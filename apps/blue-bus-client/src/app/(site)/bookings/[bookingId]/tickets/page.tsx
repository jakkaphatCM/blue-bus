import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { TicketsPage } from "@/features/booking";

interface TicketsRouteProps {
  params: Promise<{ bookingId: string }>;
}

export async function generateMetadata() {
  const t = await getTranslations("ticket");
  return { title: t("title") };
}

export async function TicketsRoute({ params }: TicketsRouteProps) {
  const { bookingId } = await params;
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent(`/bookings/${bookingId}/tickets`)}`);
  }
  // Keyed so another booking starts from a fresh query and ticket index.
  return <TicketsPage key={bookingId} bookingId={bookingId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default TicketsRoute;
