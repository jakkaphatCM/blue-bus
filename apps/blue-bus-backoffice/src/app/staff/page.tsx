import { getTranslations } from "next-intl/server";
import { StaffTripsPage } from "@/features/staff-trips";

export async function generateMetadata() {
  const t = await getTranslations("home.staff");
  return { title: t("title") };
}

export function StaffHomePage() {
  return <StaffTripsPage />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffHomePage;
