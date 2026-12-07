import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { AdminPassengersPage } from "@/features/check-in";
import { getServerAbility } from "@/lib/casl/server";
import { currentSession } from "@/lib/session";

export async function generateMetadata() {
  const t = await getTranslations("checkIn");
  return { title: t("title") };
}

export async function AdminPassengersRoute({ params }: { params: Promise<{ tripId: string }> }) {
  // Read-only Admin view: needs the manifest and the trip-management permission.
  const ability = await getServerAbility();
  if (ability.cannot("read", "Manifest") || ability.cannot("manage", "Trip")) redirect("/");
  const session = await currentSession();
  if (!session) redirect("/login");
  const { tripId } = await params;
  return <AdminPassengersPage tripId={tripId} viewerId={session.user.id} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default AdminPassengersRoute;
