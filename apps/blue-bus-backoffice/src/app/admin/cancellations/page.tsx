import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { QueuePage, type CancellationTab } from "@/features/cancellation-requests";
import { getServerAbility } from "@/lib/casl/server";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

export async function generateMetadata() {
  const t = await getTranslations("cancellations");
  return { title: t("title") };
}

export async function CancellationsPage({
  searchParams,
}: {
  searchParams: Promise<Record<string, SearchParamValue>>;
}) {
  // Same re-check as the area layouts: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "CancellationRequest")) redirect("/");
  const tab: CancellationTab =
    firstParam((await searchParams).tab) === "decided" ? "decided" : "pending";
  return <QueuePage tab={tab} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default CancellationsPage;
