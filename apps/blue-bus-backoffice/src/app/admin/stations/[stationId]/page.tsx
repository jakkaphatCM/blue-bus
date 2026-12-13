import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { StationPage } from "@/features/stations";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("stations");
  return { title: t("title") };
}

export async function StationRoute({ params }: { params: Promise<{ stationId: string }> }) {
  // Same re-check as the list page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Station")) redirect("/");
  const { stationId } = await params;
  return <StationPage stationId={stationId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default StationRoute;
