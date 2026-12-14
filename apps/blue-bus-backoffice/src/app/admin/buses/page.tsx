import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { BusListPage } from "@/features/buses";
import { getServerAbility } from "@/lib/casl/server";
import { parseCatalogueQuery } from "@/lib/catalogue-query";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("buses");
  return { title: t("title") };
}

export async function BusesRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Bus")) redirect("/");
  const params = await searchParams;
  const query = parseCatalogueQuery({
    q: firstParam(params.q),
    status: firstParam(params.status),
    type: firstParam(params.type),
  });
  return <BusListPage query={query} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BusesRoute;
