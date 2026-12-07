import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { TripPassengersBox } from "@/features/check-in";
import { TripPage } from "@/features/trips";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("trips.list");
  return { title: t("title") };
}

export async function TripRoute({ params }: { params: Promise<{ tripId: string }> }) {
  // Same re-check as the trip list: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Trip")) redirect("/");
  const { tripId } = await params;
  return <TripPage tripId={tripId} passengersBox={<TripPassengersBox tripId={tripId} />} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default TripRoute;
