import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { AreaHome } from "@/components/area-home";
import { firstName } from "@/features/auth";

export async function generateMetadata() {
  const t = await getTranslations("home.staff");
  return { title: t("title") };
}

export async function StaffHomePage() {
  const t = await getTranslations("home");
  // The layout already guarantees a signed-in staff session.
  const name = (await auth())?.user.name ?? "";
  return (
    <AreaHome
      testId="staff-home"
      greeting={t("greeting", { name: firstName(name) })}
      subtitle={t("staff.subtitle")}
      placeholder={t("staff.placeholder")}
    />
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default StaffHomePage;
