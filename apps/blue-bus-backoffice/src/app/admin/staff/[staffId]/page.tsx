import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { StaffPage, type StaffTripScope } from "@/features/staff";
import { getServerAbility } from "@/lib/casl/server";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("staff");
  return { title: t("title") };
}

export async function StaffMemberRoute({
  params,
  searchParams,
}: {
  params: Promise<{ staffId: string }>;
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the list page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Staff")) redirect("/");
  const { staffId } = await params;
  const query = await searchParams;
  const scope: StaffTripScope = firstParam(query.scope) === "past" ? "past" : "upcoming";
  return <StaffPage staffId={staffId} scope={scope} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffMemberRoute;
