import { getTranslations } from "next-intl/server";
import { PageMain } from "@/components/page-main";
import { ResetPasswordForm } from "@/features/auth";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface ResetPasswordPageProps {
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("auth.reset");
  return { title: t("title") };
}

export async function ResetPasswordPage({ searchParams }: ResetPasswordPageProps) {
  const token = firstParam((await searchParams).token);
  return (
    <PageMain className="lg:justify-center">
      <ResetPasswordForm token={token} />
    </PageMain>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default ResetPasswordPage;
