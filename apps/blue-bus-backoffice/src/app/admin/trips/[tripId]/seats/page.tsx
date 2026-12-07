import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { TripSeatsPage } from "@/features/trips";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("trips.seatsPage");
  return { title: t("title") };
}

export async function TripSeatsRoute({ params }: { params: Promise<{ tripId: string }> }) {
  // Same re-check as the trip page: the nav hides trips from staff, the server refuses them.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Trip")) redirect("/");
  const { tripId } = await params;
  return <TripSeatsPage tripId={tripId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default TripSeatsRoute;
