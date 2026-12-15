import { getTranslations } from "next-intl/server";
import { ProfilePage } from "@/features/profile";

export async function generateMetadata() {
  const t = await getTranslations("profile.page");
  return { title: t("title") };
}

export function ProfileRoute() {
  return <ProfilePage />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default ProfileRoute;
