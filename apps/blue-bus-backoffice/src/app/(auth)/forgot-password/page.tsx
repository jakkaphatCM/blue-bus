import { getTranslations } from "next-intl/server";
import { PageMain } from "@/components/page-main";
import { ForgotPasswordForm } from "@/features/auth";

export async function generateMetadata() {
  const t = await getTranslations("auth.forgot");
  return { title: t("title") };
}

export function ForgotPasswordPage() {
  return (
    <PageMain className="lg:justify-center">
      <ForgotPasswordForm />
    </PageMain>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default ForgotPasswordPage;
