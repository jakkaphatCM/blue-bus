import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { ReviewPage } from "@/features/cancellation-requests";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("cancellations");
  return { title: t("title") };
}

export async function CancellationReviewPage({
  params,
}: {
  params: Promise<{ requestId: string }>;
}) {
  // Same re-check as the queue page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "CancellationRequest")) redirect("/");
  const { requestId } = await params;
  return <ReviewPage requestId={requestId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default CancellationReviewPage;
