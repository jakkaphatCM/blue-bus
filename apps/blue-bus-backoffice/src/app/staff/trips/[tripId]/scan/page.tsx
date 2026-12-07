import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { ScannerPage } from "@/features/check-in";
import { getServerAbility } from "@/lib/casl/server";
import { currentSession } from "@/lib/session";

export async function generateMetadata() {
  const t = await getTranslations("checkIn.scanner");
  return { title: t("pageTitle") };
}

export async function ScannerRoute({ params }: { params: Promise<{ tripId: string }> }) {
  // The /staff layout guards the area; this page also needs the check-in permission itself.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "CheckIn")) redirect("/");
  const session = await currentSession();
  if (!session) redirect("/login");
  const { tripId } = await params;
  return <ScannerPage tripId={tripId} viewerId={session.user.id} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default ScannerRoute;
