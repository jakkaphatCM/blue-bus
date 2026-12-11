import { getTranslations } from "next-intl/server";
import { DashboardPage, parseDashboardRange } from "@/features/dashboard";
import { todayInBangkok } from "@/features/trips";
import { type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("dashboard");
  return { title: t("title") };
}

/** The Admin home: the dashboard. The admin layout already refuses anyone else. */
export async function AdminHomePage({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  const today = todayInBangkok(new Date());
  const { range, preset } = parseDashboardRange(await searchParams, today);
  return <DashboardPage range={range} preset={preset} today={today} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default AdminHomePage;
