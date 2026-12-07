import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { SchedulesPage, type SchedulesView } from "@/features/trips";
import { getServerAbility } from "@/lib/casl/server";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("trips.schedules");
  return { title: t("title") };
}

export async function SchedulesRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Schedule")) redirect("/");
  const params = await searchParams;
  const view: SchedulesView = firstParam(params.view) === "buses" ? "buses" : "routes";
  const raw = firstParam(params.province)?.trim();
  const province = raw === "" ? undefined : raw;
  const rawTo = firstParam(params.to)?.trim();
  const to = rawTo === "" ? undefined : rawTo;
  return <SchedulesPage province={province} to={to} view={view} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default SchedulesRoute;
