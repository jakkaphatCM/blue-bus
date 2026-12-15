import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { BusPage } from "@/features/buses";
import { getServerAbility } from "@/lib/casl/server";

export async function generateMetadata() {
  const t = await getTranslations("buses");
  return { title: t("title") };
}

export async function BusDetailRoute({ params }: { params: Promise<{ busId: string }> }) {
  // Same re-check as the list page: the nav hides this page from staff, the server refuses it.
  const ability = await getServerAbility();
  if (ability.cannot("manage", "Bus")) redirect("/");
  const { busId } = await params;
  // Keyed on the id: a move to another bus remounts the page, so no hook keeps the old id.
  return <BusPage key={busId} busId={busId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default BusDetailRoute;
