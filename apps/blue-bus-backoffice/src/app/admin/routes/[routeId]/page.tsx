import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { RoutePage } from "@/features/routes";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("routes");
  return { title: t("title") };
}

export async function RouteDetailRoute({ params }: { params: Promise<{ routeId: string }> }) {
  // Same re-check as the list page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Route")) redirect("/");
  const { routeId } = await params;
  return <RoutePage routeId={routeId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default RouteDetailRoute;
