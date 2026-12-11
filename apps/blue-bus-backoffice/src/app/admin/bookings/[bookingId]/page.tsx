import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { BookingPage } from "@/features/bookings";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("bookings");
  return { title: t("title") };
}

export async function BookingDetailRoute({ params }: { params: Promise<{ bookingId: string }> }) {
  // Same re-check as the list page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Booking")) redirect("/");
  const { bookingId } = await params;
  return <BookingPage bookingId={bookingId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BookingDetailRoute;
