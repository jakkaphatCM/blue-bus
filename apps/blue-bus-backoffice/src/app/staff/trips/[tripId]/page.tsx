import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { StaffTripPage } from "@/features/check-in";
import { getServerAbility } from "@/lib/casl/server";
import { currentSession } from "@/lib/session";

export async function generateMetadata() {
  const t = await getTranslations("checkIn.page");
  return { title: t("title") };
}

export async function StaffTripRoute({
  params,
  searchParams,
}: {
  params: Promise<{ tripId: string }>;
  searchParams: Promise<{ lookup?: string }>;
}) {
  // The /staff layout guards the area; this page also needs the check-in permission itself.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "CheckIn")) redirect("/");
  const session = await currentSession();
  if (!session) redirect("/login");
  const { tripId } = await params;
  const { lookup } = await searchParams;
  return <StaffTripPage tripId={tripId} viewerId={session.user.id} focusLookup={lookup === "1"} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffTripRoute;
