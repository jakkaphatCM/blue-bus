import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { parseListQuery, TripsPage, todayInBangkok } from "@/features/trips";
import { getServerAbility } from "@/lib/casl/server";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("trips.list");
  return { title: t("title") };
}

export async function TripsRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Trip")) redirect("/");
  const params = await searchParams;
  const today = todayInBangkok(new Date());
  const query = parseListQuery(
    {
      date: firstParam(params.date),
      province: firstParam(params.province),
      routeId: firstParam(params.routeId),
      status: firstParam(params.status),
      page: firstParam(params.page),
      perPage: firstParam(params.perPage),
    },
    today,
  );
  return <TripsPage query={query} today={today} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default TripsRoute;
