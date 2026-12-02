import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { AreaHome } from "@/components/area-home";
import { firstName } from "@/features/auth";

export async function generateMetadata() {
  const t = await getTranslations("home.admin");
  return { title: t("title") };
}

export async function AdminHomePage() {
  const t = await getTranslations("home");
  // The layout already guarantees a signed-in admin session.
  const name = (await auth())?.user.name ?? "";
  return (
    <AreaHome
      testId="admin-home"
      greeting={t("greeting", { name: firstName(name) })}
      subtitle={t("admin.subtitle")}
      placeholder={t("admin.placeholder")}
    />
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default AdminHomePage;
