import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { BookingsPage, parseBookingFilters } from "@/features/bookings";
import { todayInBangkok } from "@/features/trips";
import { getServerAbility } from "@/lib/casl/server";
import { type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("bookings");
  return { title: t("title") };
}

export async function BookingsRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Booking")) redirect("/");
  const filters = parseBookingFilters(await searchParams);
  return <BookingsPage filters={filters} today={todayInBangkok(new Date())} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BookingsRoute;
