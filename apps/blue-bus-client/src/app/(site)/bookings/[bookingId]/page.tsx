import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { BookingPage } from "@/features/booking";

interface BookingDetailPageProps {
  params: Promise<{ bookingId: string }>;
}

export async function generateMetadata() {
  const t = await getTranslations("booking");
  return { title: t("yourBooking") };
}

export async function BookingDetailRoute({ params }: BookingDetailPageProps) {
  const { bookingId } = await params;
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent(`/bookings/${bookingId}`)}`);
  }
  // Keyed so another booking starts from a fresh query and countdown.
  return <BookingPage key={bookingId} bookingId={bookingId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BookingDetailRoute;
