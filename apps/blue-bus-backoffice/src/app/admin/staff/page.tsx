import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { StaffListPage, type StaffStatus } from "@/features/staff";
import { getServerAbility } from "@/lib/casl/server";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("staff");
  return { title: t("title") };
}

export async function StaffRoute({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Staff")) redirect("/");
  const params = await searchParams;
  const status: StaffStatus = firstParam(params.status) === "inactive" ? "inactive" : "active";
  return <StaffListPage status={status} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffRoute;
