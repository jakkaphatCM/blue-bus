import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { RouteListPage } from "@/features/routes";
import { getServerAbility } from "@/lib/casl/server";
import { parseCatalogueQuery } from "@/lib/catalogue-query";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("routes");
  return { title: t("title") };
}

export async function RoutesRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Route")) redirect("/");
  const params = await searchParams;
  const query = parseCatalogueQuery({
    q: firstParam(params.q),
    status: firstParam(params.status),
  });
  return <RouteListPage query={query} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default RoutesRoute;
